package dhttp

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
	utls "github.com/bogdanfinn/utls"
)

// 指纹客户端缓存：同 profile+proxy+timeout+redirect 复用 TLS/H2 连接。
var fingerprintClientCache sync.Map // key → *fpCacheEntry

type fpCacheEntry struct {
	mu     sync.Mutex
	client tls_client.HttpClient
}

// ErrTLSProfile 表示 TLS 指纹名称未知或自定义参数非法。
var ErrTLSProfile = errors.New("未知TLS指纹")

// TLS 版本号，用于 TLSSpec.MinVersion / MaxVersion。
const (
	TLS12 uint16 = 0x0303
	TLS13 uint16 = 0x0304
)

// TLSProfile TLS 指纹配置；Name 为空时使用默认浏览器指纹。
type TLSProfile struct {
	Name                 string   // 内置指纹名，如 chrome_133；见 TLS.Profiles()
	ForceHTTP1           bool     // true=强制 HTTP/1.1（不协商 H2）
	InsecureSkipVerify   bool     // true=跳过证书校验（仅调试）
	RandomExtensionOrder bool     // true=随机化扩展顺序
	Spec                 *TLSSpec // 自定义 ClientHello；非空时覆盖 Name 的 TLS 层参数
}

// TLSSpec 自定义 ClientHello 参数；未填字段沿用 Base 指纹。
type TLSSpec struct {
	Base          string   // 作为模板的指纹名；空=默认指纹
	MinVersion    uint16   // 最低 TLS 版本，如 TLS12 / TLS13
	MaxVersion    uint16   // 最高 TLS 版本
	CipherSuites  []uint16 // 密码套件（按顺序）
	Curves        []uint16 // 椭圆曲线（按顺序）
	SigAlgs       []uint16 // 签名算法（按顺序）
	ALPN          []string // ALPN 协议列表，如 h2 / http/1.1
	DisableGREASE bool     // true=移除 GREASE 扩展
}

// doer 发送请求的最小接口，*http.Client 与指纹客户端均满足。
type doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Doer 发送 HTTP 请求的最小接口（供下载器等模块复用）。
type Doer = doer

// NewDoer 构建请求发送器：fingerprint 为空时返回普通 http.Client，
// 否则返回 TLS/H2 指纹一致的自定义客户端（供下载器等模块复用）。
func NewDoer(timeout time.Duration, proxy string, fingerprint any) (Doer, error) {
	profile, err := normalizeTLSProfile(fingerprint)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return &http.Client{Timeout: timeout}, nil
	}
	return newFingerprintClient(profile, timeout, proxy, newSimpleJar(""), false)
}

// normalizeTLSProfile 把 SendOptions.Fingerprint 归一化为 *TLSProfile。
func normalizeTLSProfile(fingerprint any) (*TLSProfile, error) {
	switch v := fingerprint.(type) {
	case nil:
		return nil, nil
	case string:
		if strings.TrimSpace(v) == "" {
			return nil, nil
		}
		return &TLSProfile{Name: v}, nil
	case *TLSProfile:
		return v, nil
	case TLSProfile:
		profile := v
		return &profile, nil
	default:
		return nil, ErrTLSProfile
	}
}

// normalizeProfileName 统一指纹名格式（小写、空格转下划线）。
func normalizeProfileName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.ReplaceAll(name, " ", "_")
}

// defaultProfileName 返回当前版本可用的默认 Chrome 指纹名。
func defaultProfileName() string {
	for _, name := range []string{"chrome_133", "chrome_131", "chrome_124", "chrome_120"} {
		if _, ok := profiles.MappedTLSClients[name]; ok {
			return name
		}
	}
	names := TLSProfileNames()
	for _, name := range names {
		if strings.HasPrefix(name, "chrome_") {
			return name
		}
	}
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

// TLSProfileNames 返回全部内置指纹名（已排序）。
func TLSProfileNames() []string {
	names := make([]string, 0, len(profiles.MappedTLSClients))
	for name := range profiles.MappedTLSClients {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// newFingerprintClient 按配置构建 tls-client 实例（TLS/H2 指纹一致）。
func newFingerprintClient(profile *TLSProfile, timeout time.Duration, proxy string, jar *simpleJar, noRedirect bool) (doer, error) {
	name := normalizeProfileName(profile.Name)
	if name == "" {
		name = defaultProfileName()
	}

	var clientProfile profiles.ClientProfile
	if profile.Spec != nil {
		custom, err := buildCustomProfile(profile.Spec)
		if err != nil {
			return nil, err
		}
		clientProfile = custom
	} else {
		builtin, ok := profiles.MappedTLSClients[name]
		if !ok {
			return nil, ErrTLSProfile
		}
		clientProfile = builtin
	}

	seconds := int(timeout.Seconds())
	if seconds < 1 {
		seconds = 10
	}
	options := []tls_client.HttpClientOption{
		tls_client.WithClientProfile(clientProfile),
		tls_client.WithTimeoutSeconds(seconds),
		tls_client.WithCookieJar(fhttpJar{jar: jar}),
	}
	if strings.TrimSpace(proxy) != "" {
		options = append(options, tls_client.WithProxyUrl(proxy))
	}
	if profile.ForceHTTP1 {
		options = append(options, tls_client.WithForceHttp1())
	}
	if profile.InsecureSkipVerify {
		options = append(options, tls_client.WithInsecureSkipVerify())
	}
	if profile.RandomExtensionOrder {
		options = append(options, tls_client.WithRandomTLSExtensionOrder())
	}
	if noRedirect {
		options = append(options, tls_client.WithNotFollowRedirects())
	}
	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
	if err != nil {
		return nil, err
	}
	return fingerprintDoer{client: client}, nil
}

func fingerprintCacheKey(profile *TLSProfile, timeout time.Duration, proxy string, noRedirect bool) string {
	name := normalizeProfileName(profile.Name)
	if name == "" {
		name = defaultProfileName()
	}
	seconds := int(timeout.Seconds())
	if seconds < 1 {
		seconds = 10
	}
	return fmt.Sprintf("%s|%s|%d|%t|%t|%t|%t",
		name, strings.TrimSpace(proxy), seconds, noRedirect,
		profile.ForceHTTP1, profile.InsecureSkipVerify, profile.RandomExtensionOrder)
}

// cachedFingerprintClient 复用同配置的 tls-client；自定义 Spec 不缓存。
// 每次 Do 前挂上本请求的 jar，并对同 key 串行化，避免 Cookie 串扰。
func cachedFingerprintClient(profile *TLSProfile, timeout time.Duration, proxy string, jar *simpleJar, noRedirect bool) (doer, error) {
	if profile != nil && profile.Spec != nil {
		return newFingerprintClient(profile, timeout, proxy, jar, noRedirect)
	}
	key := fingerprintCacheKey(profile, timeout, proxy, noRedirect)
	if cached, ok := fingerprintClientCache.Load(key); ok {
		return cachedFingerprintDoer{entry: cached.(*fpCacheEntry), jar: jar}, nil
	}
	raw, err := newFingerprintClient(profile, timeout, proxy, jar, noRedirect)
	if err != nil {
		return nil, err
	}
	fp, ok := raw.(fingerprintDoer)
	if !ok || fp.client == nil {
		return raw, nil
	}
	entry := &fpCacheEntry{client: fp.client}
	actual, loaded := fingerprintClientCache.LoadOrStore(key, entry)
	if loaded {
		// 竞态下已有缓存：关掉新建实例的空闲连接，改用已有。
		fp.CloseIdleConnections()
		return cachedFingerprintDoer{entry: actual.(*fpCacheEntry), jar: jar}, nil
	}
	return cachedFingerprintDoer{entry: entry, jar: jar}, nil
}

// cachedFingerprintDoer 在持锁下切换 CookieJar 再发请求，连接池仍属同一 HttpClient。
type cachedFingerprintDoer struct {
	entry *fpCacheEntry
	jar   *simpleJar
}

func (d cachedFingerprintDoer) Do(req *http.Request) (*http.Response, error) {
	d.entry.mu.Lock()
	defer d.entry.mu.Unlock()
	if d.jar != nil {
		d.entry.client.SetCookieJar(fhttpJar{jar: d.jar})
	}
	return fingerprintDoer{client: d.entry.client}.Do(req)
}

// buildCustomProfile 以 Base 指纹为模板，覆盖 ClientHello 参数。
func buildCustomProfile(spec *TLSSpec) (profiles.ClientProfile, error) {
	baseName := normalizeProfileName(spec.Base)
	if baseName == "" {
		baseName = defaultProfileName()
	}
	base, ok := profiles.MappedTLSClients[baseName]
	if !ok {
		return profiles.ClientProfile{}, ErrTLSProfile
	}
	hello, err := base.GetClientHelloSpec()
	if err != nil {
		return profiles.ClientProfile{}, err
	}
	if spec.MinVersion != 0 {
		hello.TLSVersMin = spec.MinVersion
	}
	if spec.MaxVersion != 0 {
		hello.TLSVersMax = spec.MaxVersion
	}
	if len(spec.CipherSuites) > 0 {
		hello.CipherSuites = spec.CipherSuites
	}

	extensions := make([]utls.TLSExtension, 0, len(hello.Extensions))
	for _, oneExtension := range hello.Extensions {
		switch ext := oneExtension.(type) {
		case *utls.SupportedCurvesExtension:
			if len(spec.Curves) > 0 {
				ext.Curves = toCurveIDs(spec.Curves)
			}
		case *utls.SignatureAlgorithmsExtension:
			if len(spec.SigAlgs) > 0 {
				ext.SupportedSignatureAlgorithms = toSignatureSchemes(spec.SigAlgs)
			}
		case *utls.ALPNExtension:
			if len(spec.ALPN) > 0 {
				ext.AlpnProtocols = spec.ALPN
			}
		case *utls.UtlsGREASEExtension:
			if spec.DisableGREASE {
				continue
			}
		}
		extensions = append(extensions, oneExtension)
	}
	hello.Extensions = extensions

	seed, err := utls.NewPRNGSeed()
	if err != nil {
		return profiles.ClientProfile{}, err
	}
	clientHelloID := utls.ClientHelloID{
		Client:  "Custom",
		Version: "1",
		Seed:    seed,
		SpecFactory: func() (utls.ClientHelloSpec, error) {
			snapshot := hello
			return snapshot, nil
		},
	}
	return profiles.NewClientProfile(
		clientHelloID,
		base.GetSettings(),
		base.GetSettingsOrder(),
		base.GetPseudoHeaderOrder(),
		base.GetConnectionFlow(),
		base.GetPriorities(),
		base.GetHeaderPriority(),
		base.GetStreamID(),
		base.GetAllowHTTP(),
		base.GetHttp3Settings(),
		base.GetHttp3SettingsOrder(),
		base.GetHttp3PriorityParam(),
		base.GetHttp3PseudoHeaderOrder(),
		base.GetHttp3SendGreaseFrames(),
	), nil
}

// toCurveIDs 把 uint16 曲线编号转为 utls.CurveID。
func toCurveIDs(values []uint16) []utls.CurveID {
	curves := make([]utls.CurveID, len(values))
	for i, value := range values {
		curves[i] = utls.CurveID(value)
	}
	return curves
}

// toSignatureSchemes 把 uint16 签名算法编号转为 utls.SignatureScheme。
func toSignatureSchemes(values []uint16) []utls.SignatureScheme {
	schemes := make([]utls.SignatureScheme, len(values))
	for i, value := range values {
		schemes[i] = utls.SignatureScheme(value)
	}
	return schemes
}

// simpleJar 全局 Cookie 容器：跨域保留，模拟爬虫常见行为。
type simpleJar struct {
	mu         sync.Mutex
	cookies    map[string]string
	incoming   map[string]string // 本次 SetCookies 写入（供会话 merge）
	incomingDel []string         // 本次删除的键
}

// newSimpleJar 用已有 Cookie 串创建容器。
func newSimpleJar(cookieStr string) *simpleJar {
	return &simpleJar{cookies: parseCookieString(cookieStr)}
}

// SetCookies 写入 Cookie；值为空视为删除。
func (j *simpleJar) SetCookies(_ *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, cookie := range cookies {
		if cookie == nil || cookie.Name == "" {
			continue
		}
		if cookie.MaxAge < 0 || cookie.Value == "" {
			delete(j.cookies, cookie.Name)
			if j.incoming != nil {
				delete(j.incoming, cookie.Name)
			}
			j.incomingDel = append(j.incomingDel, cookie.Name)
			continue
		}
		j.cookies[cookie.Name] = cookie.Value
		if j.incoming == nil {
			j.incoming = make(map[string]string)
		}
		j.incoming[cookie.Name] = cookie.Value
	}
}

// takeIncoming 取出并清空本次 SetCookies 增量（供 Session 锁内 merge）。
func (j *simpleJar) takeIncoming() (set map[string]string, del []string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	set = j.incoming
	del = j.incomingDel
	j.incoming = nil
	j.incomingDel = nil
	if set == nil {
		set = map[string]string{}
	}
	return set, del
}

// Cookies 返回全部 Cookie（忽略域名与路径限制）。
func (j *simpleJar) Cookies(_ *url.URL) []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	result := make([]*http.Cookie, 0, len(j.cookies))
	for name, value := range j.cookies {
		result = append(result, &http.Cookie{Name: name, Value: value})
	}
	return result
}

// snapshot 返回 Cookie 映射副本。
func (j *simpleJar) snapshot() map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return cloneCookieMap(j.cookies)
}

// String 返回 "a=1; b=2" 形式的 Cookie 串。
func (j *simpleJar) String() string {
	return cookieMapToString(j.snapshot())
}

// fingerprintDoer 把 tls-client（fhttp 类型）适配为 net/http Doer。
type fingerprintDoer struct {
	client tls_client.HttpClient
}

// CloseIdleConnections 关闭空闲连接，释放 tls-client 后台资源。
func (d fingerprintDoer) CloseIdleConnections() {
	if d.client != nil {
		d.client.CloseIdleConnections()
	}
}

// CloseIdle 若 Doer 支持 CloseIdleConnections 则调用（指纹客户端 / *http.Client）。
func CloseIdle(d Doer) {
	type idleCloser interface {
		CloseIdleConnections()
	}
	if c, ok := d.(idleCloser); ok {
		c.CloseIdleConnections()
	}
}

// Do 把 net/http 请求转为 fhttp 请求发送，再把响应转回 net/http。
func (d fingerprintDoer) Do(req *http.Request) (*http.Response, error) {
	var body io.Reader
	if req.Body != nil {
		body = req.Body
	}
	freq, err := fhttp.NewRequestWithContext(req.Context(), req.Method, req.URL.String(), body)
	if err != nil {
		return nil, err
	}
	for key, values := range req.Header {
		freq.Header[key] = append([]string(nil), values...)
	}
	freq.Host = req.Host
	freq.ContentLength = req.ContentLength

	fresp, err := d.client.Do(freq)
	if err != nil {
		return nil, err
	}
	header := make(http.Header, len(fresp.Header))
	for key, values := range fresp.Header {
		header[key] = append([]string(nil), values...)
	}
	return &http.Response{
		Status:        fresp.Status,
		StatusCode:    fresp.StatusCode,
		Proto:         fresp.Proto,
		ProtoMajor:    fresp.ProtoMajor,
		ProtoMinor:    fresp.ProtoMinor,
		Header:        header,
		Body:          fresp.Body,
		ContentLength: fresp.ContentLength,
		Request:       req,
	}, nil
}

// fhttpJar 把 fhttp.CookieJar 适配到 net/http CookieJar。
type fhttpJar struct {
	jar *simpleJar
}

// SetCookies 接收 fhttp Cookie 并写入通用容器。
func (j fhttpJar) SetCookies(u *url.URL, cookies []*fhttp.Cookie) {
	list := make([]*http.Cookie, 0, len(cookies))
	for _, cookie := range cookies {
		if cookie == nil {
			continue
		}
		list = append(list, &http.Cookie{
			Name:   cookie.Name,
			Value:  cookie.Value,
			MaxAge: cookie.MaxAge,
			Path:   cookie.Path,
			Domain: cookie.Domain,
			Secure: cookie.Secure,
		})
	}
	j.jar.SetCookies(u, list)
}

// Cookies 返回全部 Cookie 的 fhttp 形式。
func (j fhttpJar) Cookies(u *url.URL) []*fhttp.Cookie {
	stdCookies := j.jar.Cookies(u)
	list := make([]*fhttp.Cookie, 0, len(stdCookies))
	for _, cookie := range stdCookies {
		list = append(list, &fhttp.Cookie{Name: cookie.Name, Value: cookie.Value})
	}
	return list
}
