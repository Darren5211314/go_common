package dhttp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ErrEmptyURL 表示传入的 URL 为空。
var (
	ErrEmptyURL = errors.New("URL为空")
	// ErrProxyRequired Pool 模式要求代理池，但当前没有可用代理。
	ErrProxyRequired = errors.New("要求使用代理，但当前没有可用代理")
	// ErrProxyAddrEmpty 代理模式为 manual 但未填写代理地址。
	ErrProxyAddrEmpty = errors.New("代理模式为 manual，但未填写代理地址")

	defaultClientOnce sync.Once
	defaultClientInst *Client
)

// 代理模式：直连 / 完全走代理池 / 指定代理。
const (
	ProxyDirect  = "direct" // 强制直连；重试仍直连
	ProxyViaPool = "pool"   // 必须从代理池取；Session 粘性；重试换新池 IP
	ProxyManual  = "manual" // 使用 Proxy 指定地址；重试仍用同一 IP，不回落池
)

// 代理池 最小接口，避免强耦合具体类型。
type proxyPool interface {
	GetProxy(waitTime int) (string, error)
}

// proxyRemover 可选接口：池失败时拉黑刚连不上的代理。
type proxyRemover interface {
	Remove(proxy string)
}

func removePoolProxy(pool proxyPool, proxy string) {
	if pool == nil || strings.TrimSpace(proxy) == "" {
		return
	}
	if r, ok := pool.(proxyRemover); ok {
		r.Remove(proxy)
	}
}

// RequestProgress 单次 Send 过程进度（供 OnProgress）。
type RequestProgress struct {
	Attempt     int    // 当前第几次（从 1）
	MaxAttempts int    // 本次最大尝试次数
	Phase       string // get_proxy | send | retry | done
	Proxy       string // 当前代理 URL；直连为空
	Err         string // 失败/重试原因；无则为空
	Msg         string // 简短说明，便于直接打日志
	ProxyWaitMs int64  // 本次取代理等待耗时；未真正 GetProxy 则为 0
	StatusCode  int    // send 失败带响应、retry、done 时填；否则 0
	ElapsedMs   int64  // 本次 doOnce 耗时；get_proxy 阶段为 0
}

// SendOptions 可选请求参数；未填字段用零值默认。
type SendOptions struct {
	Context          context.Context   // 控制请求生命周期；nil=context.Background()
	Data             any               // 发送体；nil/空串=无 body；[]byte/string 原样；map[string]string=表单。默认 nil
	Cookie           string            // 额外 Cookie；空=不加。支持 a=1; b=2 与 a=1&b=2。默认 ""
	Headers          map[string]string // 协议头；nil=无额外头。默认 nil
	NoRedirect       bool              // true=禁止跟随重定向；false=跟随。默认 false
	UseProxy         bool              // 兼容字段：false=Direct；true 且 Proxy 非空=Manual；true 且 Proxy 空=ViaPool。默认 false
	ProxyMode        string            // 显式代理模式：direct / pool / manual（常量 ProxyDirect/ProxyViaPool/ProxyManual）
	Proxy            string            // 手动代理 URL；ProxyMode=manual 时必填。默认 ""
	MaxRetries       int               // 最大尝试次数（含首次）；<=0 用内置默认 3；=1 表示不重试。默认 0→3
	RetryBackoffMs   int               // 重试基数毫秒（指数退避，封顶 2s）；0=默认 200；<0=零间隔
	Timeout          int               // 超时秒；<=0 用内置默认 10。默认 0→10
	CloseMergeCookie bool              // false=自动合并 Cookie；true=关闭合并。默认 false
	Fingerprint      any               // TLS 指纹；nil/""=普通 net/http；string=内置名；*TLSProfile=自定义
	OnProgress       func(RequestProgress) // 可 nil；回调内勿做耗时阻塞
}

// Client HTTP 客户端；零值不可用，请通过 HTTP 命名空间或 NewSession 获取。
type Client struct {
	mu sync.Mutex

	proxyPoolInst     proxyPool // 代理池；nil 表示不使用池
	defaultTimeoutSec int       // 默认超时秒数
	defaultRetries    int       // 默认最大尝试次数
}

func newClient() *Client {
	return &Client{
		defaultTimeoutSec: 10,
		defaultRetries:    3,
	}
}

func defaultClient() *Client {
	defaultClientOnce.Do(func() {
		defaultClientInst = newClient()
	})
	return defaultClientInst
}

func normalizeOptions(opts []SendOptions) SendOptions {
	if len(opts) == 0 {
		return SendOptions{}
	}
	return opts[0]
}

// SetProxyPool 设置代理池（需实现 GetProxy）；传 nil 表示不使用池。
func (c *Client) SetProxyPool(pool proxyPool) {
	c.mu.Lock()
	c.proxyPoolInst = pool
	c.mu.Unlock()
}

// NewSession 基于当前客户端配置创建会话（Cookie 持久 + 代理粘性）。
func (c *Client) NewSession() *Session {
	c.mu.Lock()
	defer c.mu.Unlock()
	return &Session{
		client: c,
		Cookie: make(map[string]string),
	}
}

// Session 保持 Cookie 与粘性代理（仅记录池代理）。
type Session struct {
	client      *Client
	mu          sync.Mutex
	Cookie      map[string]string // 当前会话 Cookie（键值对）
	stickyProxy string            // 粘性池代理；空表示未绑定
}

// Send 使用会话发送请求（自动带上会话 Cookie 与粘性代理）。
func (s *Session) Send(method, url string, opts ...SendOptions) (*Response, error) {
	return s.client.sendInternal(s, method, url, normalizeOptions(opts))
}

// SendContext 带 context 发送；ctx 取消会中止请求。
func (s *Session) SendContext(ctx context.Context, method, url string, opts ...SendOptions) (*Response, error) {
	options := normalizeOptions(opts)
	options.Context = ctx
	return s.client.sendInternal(s, method, url, options)
}

// SetCookie 用整串 Cookie 覆盖会话（a=1; b=2）；空值项跳过。
func (s *Session) SetCookie(raw string) {
	parsed := parseCookieString(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Cookie = parsed
}

// StickyProxy 返回 Session 在 ProxyViaPool 成功后绑定的粘性代理；未绑定为空。
func (s *Session) StickyProxy() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stickyProxy
}

// ClearStickyProxy 清除粘性代理；下次 ProxyViaPool 请求会重新从池取 IP（并发出 get_proxy 进度）。
func (s *Session) ClearStickyProxy() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.stickyProxy = ""
	s.mu.Unlock()
}

// Send 单次请求（无会话粘性；Pool 模式每次从池取，不持久粘性）。
func (c *Client) Send(method, url string, opts ...SendOptions) (*Response, error) {
	return c.sendInternal(nil, method, url, normalizeOptions(opts))
}

// SendContext 带 context 发送单次请求；ctx 取消会中止请求。
func (c *Client) SendContext(ctx context.Context, method, url string, opts ...SendOptions) (*Response, error) {
	options := normalizeOptions(opts)
	options.Context = ctx
	return c.sendInternal(nil, method, url, options)
}

func emitProgress(cb func(RequestProgress), p RequestProgress) {
	if cb == nil {
		return
	}
	cb(p)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func respStatus(resp *Response) int {
	if resp == nil {
		return 0
	}
	return resp.statusCode
}

func respElapsed(resp *Response) int64 {
	if resp == nil {
		return 0
	}
	return resp.elapsedMs
}

func willFetchPoolProxy(session *Session, mode, curProxy string) bool {
	if mode != ProxyViaPool || curProxy != "" {
		return false
	}
	if session != nil {
		session.mu.Lock()
		sticky := session.stickyProxy
		session.mu.Unlock()
		if sticky != "" {
			return false
		}
	}
	return true
}

func (c *Client) sendInternal(session *Session, method, url string, opts SendOptions) (*Response, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, ErrEmptyURL
	}
	ctx := opts.Context
	if ctx == nil {
		ctx = context.Background()
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodGet
	}
	manualProxy := strings.TrimSpace(opts.Proxy)
	mode := resolveProxyMode(opts)
	if mode == ProxyManual && manualProxy == "" {
		return nil, ErrProxyAddrEmpty
	}

	c.mu.Lock()
	defaultTimeout := c.defaultTimeoutSec
	defaultRetry := c.defaultRetries
	pool := c.proxyPoolInst
	c.mu.Unlock()

	timeoutSec := opts.Timeout
	maxAttempts := opts.MaxRetries
	if timeoutSec <= 0 {
		timeoutSec = defaultTimeout
	}
	if maxAttempts <= 0 {
		maxAttempts = defaultRetry
	}
	timeout := time.Duration(timeoutSec) * time.Second
	mergeCookie := !opts.CloseMergeCookie
	onProg := opts.OnProgress

	var lastErr error
	var lastResp *Response
	curProxy := ""

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			lastErr = err
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "done", Err: errText(err), Msg: "上下文已取消",
			})
			break
		}

		fetching := willFetchPoolProxy(session, mode, curProxy)
		if fetching {
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "get_proxy", Msg: "正在获取代理",
			})
		}

		selected, fromManual, proxyWaitMs, pickErr := c.pickProxy(session, mode, manualProxy, pool, curProxy, timeoutSec)
		if pickErr != nil {
			lastErr = pickErr
			fatalPick := errors.Is(pickErr, ErrProxyRequired) || errors.Is(pickErr, ErrProxyAddrEmpty)
			if fatalPick || attempt >= maxAttempts || ctx.Err() != nil {
				emitProgress(onProg, RequestProgress{
					Attempt: attempt, MaxAttempts: maxAttempts,
					Phase: "done", Err: errText(pickErr), Msg: "取代理失败",
					ProxyWaitMs: proxyWaitMs,
				})
				break
			}
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "retry", Err: errText(pickErr), Msg: "取代理失败，将重试",
				ProxyWaitMs: proxyWaitMs,
			})
			if waitErr := waitBeforeRetry(ctx, attempt, opts.RetryBackoffMs); waitErr != nil {
				lastErr = waitErr
				emitProgress(onProg, RequestProgress{
					Attempt: attempt, MaxAttempts: maxAttempts,
					Phase: "done", Err: errText(waitErr), Msg: "上下文已取消",
					ProxyWaitMs: proxyWaitMs,
				})
				break
			}
			continue
		}
		curProxy = selected

		sendMsg := "直连请求"
		if selected != "" {
			sendMsg = "代理请求"
		}
		emitProgress(onProg, RequestProgress{
			Attempt: attempt, MaxAttempts: maxAttempts,
			Phase: "send", Proxy: selected, Msg: sendMsg,
			ProxyWaitMs: proxyWaitMs,
		})

		resp, err := c.doOnce(ctx, session, method, url, opts, timeout, mergeCookie, selected)
		lastResp = resp
		lastErr = err

		if err == nil {
			// 仅 Pool 成功才写会话粘性；Manual/Direct 不污染粘性
			if session != nil && mode == ProxyViaPool && selected != "" {
				session.mu.Lock()
				session.stickyProxy = selected
				session.mu.Unlock()
			}
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "done", Proxy: selected, Msg: "请求成功",
				ProxyWaitMs: proxyWaitMs,
				StatusCode:  respStatus(resp),
				ElapsedMs:   respElapsed(resp),
			})
			return resp, nil
		}

		// 池代理失败：拉黑，避免立刻再取到同一坏 IP。
		if mode == ProxyViaPool {
			removePoolProxy(pool, selected)
		}

		if !isRetryable(err, resp, ctx) || attempt >= maxAttempts {
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "done", Proxy: selected, Err: errText(err), Msg: "请求失败",
				ProxyWaitMs: proxyWaitMs,
				StatusCode:  respStatus(resp),
				ElapsedMs:   respElapsed(resp),
			})
			break
		}

		emitProgress(onProg, RequestProgress{
			Attempt: attempt, MaxAttempts: maxAttempts,
			Phase: "retry", Proxy: selected, Err: errText(err), Msg: "请求失败，将重试",
			ProxyWaitMs: proxyWaitMs,
			StatusCode:  respStatus(resp),
			ElapsedMs:   respElapsed(resp),
		})

		if waitErr := waitBeforeRetry(ctx, attempt, opts.RetryBackoffMs); waitErr != nil {
			lastErr = waitErr
			emitProgress(onProg, RequestProgress{
				Attempt: attempt, MaxAttempts: maxAttempts,
				Phase: "done", Proxy: selected, Err: errText(waitErr), Msg: "上下文已取消",
				ProxyWaitMs: proxyWaitMs,
				StatusCode:  respStatus(resp),
				ElapsedMs:   respElapsed(resp),
			})
			break
		}

		if mode == ProxyManual || fromManual {
			// 指定代理失败重试：仍用同一手动 IP
			curProxy = manualProxy
			continue
		}
		if mode == ProxyDirect {
			curProxy = ""
			continue
		}
		// Pool 失败：清空粘性，下次从池换新 IP
		if session != nil {
			session.mu.Lock()
			if session.stickyProxy == curProxy {
				session.stickyProxy = ""
			}
			session.mu.Unlock()
		}
		curProxy = ""
	}
	if lastResp != nil {
		return lastResp, lastErr
	}
	return nil, lastErr
}

// resolveProxyMode 归一化代理模式；ProxyMode 为空时按 UseProxy/Proxy 推断。
func resolveProxyMode(opts SendOptions) string {
	switch strings.ToLower(strings.TrimSpace(opts.ProxyMode)) {
	case ProxyDirect:
		return ProxyDirect
	case ProxyViaPool:
		return ProxyViaPool
	case ProxyManual:
		return ProxyManual
	}
	if !opts.UseProxy {
		return ProxyDirect
	}
	if strings.TrimSpace(opts.Proxy) != "" {
		return ProxyManual
	}
	return ProxyViaPool
}

// pickProxy 选择代理，返回 (代理URL, 是否来自手动, GetProxy 等待毫秒, error)。
// waitMs 仅在真正调用池 GetProxy 时非 0（sticky/curProxy 命中为 0）。
func (c *Client) pickProxy(session *Session, mode, manualProxy string, pool proxyPool, curProxy string, timeoutSec int) (string, bool, int64, error) {
	switch mode {
	case ProxyDirect:
		return "", false, 0, nil
	case ProxyManual:
		return manualProxy, true, 0, nil
	case ProxyViaPool:
		// 本轮已选定（重试循环里 Direct 不会走到这；Manual 已返回）
		if curProxy != "" {
			return curProxy, false, 0, nil
		}
		if session != nil {
			session.mu.Lock()
			sticky := session.stickyProxy
			session.mu.Unlock()
			if sticky != "" {
				return sticky, false, 0, nil
			}
		}
		if pool == nil {
			return "", false, 0, ErrProxyRequired
		}
		wait := timeoutSec
		if wait <= 0 {
			wait = 5
		}
		start := time.Now()
		got, err := pool.GetProxy(wait)
		waitMs := time.Since(start).Milliseconds()
		if waitMs <= 0 {
			waitMs = 1
		}
		if err != nil {
			return "", false, waitMs, err
		}
		if got == "" {
			return "", false, waitMs, ErrProxyRequired
		}
		return got, false, waitMs, nil
	default:
		return "", false, 0, ErrProxyRequired
	}
}

func (c *Client) doOnce(ctx context.Context, session *Session, method, url string, opts SendOptions, timeout time.Duration, mergeCookie bool, proxy string) (*Response, error) {
	startTime := time.Now()

	body, contentType, err := encodeData(opts.Data)
	if err != nil {
		return nil, err
	}

	reqCookies := parseCookieString(opts.Cookie)
	merged := make(map[string]string, len(reqCookies)+8)
	if mergeCookie && session != nil {
		// 一次性拷贝会话 Cookie，避免后续多次 merge 重新分配。
		session.mu.Lock()
		for k, oneItem := range session.Cookie {
			if k == "" || strings.TrimSpace(oneItem) == "" {
				continue
			}
			merged[k] = oneItem
		}
		session.mu.Unlock()
	}
	for k, oneItem := range reqCookies {
		merged[k] = oneItem
	}
	cookieStr := cookieMapToString(merged)
	jar := cloneCookieMap(merged) // 跟随重定向过程中累积（已过滤空值）
	setAccum := make(map[string]string) // 仅本次响应链 Set-Cookie，供会话 merge

	fpProfile, err := normalizeTLSProfile(opts.Fingerprint)
	if err != nil {
		return nil, err
	}
	var fpJar *simpleJar
	var client doer
	var jarMu sync.Mutex

	if fpProfile != nil {
		fpJar = newSimpleJar(cookieStr)
		fpClient, err := cachedFingerprintClient(fpProfile, timeout, proxy, fpJar, opts.NoRedirect)
		if err != nil {
			return nil, err
		}
		client = fpClient
		// 缓存客户端勿 CloseIdle：连接池需跨请求复用。
	} else {
		var transport http.RoundTripper
		if strings.TrimSpace(proxy) == "" {
			transport = directTransport()
		} else {
			tripper, err := proxyTransport(proxy)
			if err != nil {
				return nil, err
			}
			transport = tripper
		}

		if !opts.NoRedirect {
			base := transport
			transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				jarMu.Lock()
				if s := cookieMapToString(jar); s != "" {
					req.Header.Set("Cookie", s)
				}
				jarMu.Unlock()
				resp, err := base.RoundTrip(req)
				if resp != nil {
					got := cookiesFromResponse(resp.Header)
					jarMu.Lock()
					jar = mergeCookieMaps(jar, got)
					mergeCookies(setAccum, got)
					jarMu.Unlock()
				}
				return resp, err
			})
		}

		stdClient := &http.Client{
			Timeout:   timeout,
			Transport: transport,
		}
		if opts.NoRedirect {
			stdClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}
		} else {
			stdClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("stopped after 10 redirects")
				}
				// 标准库跨域会剥 Cookie；此处用累积 jar 写回
				jarMu.Lock()
				if s := cookieMapToString(jar); s != "" {
					req.Header.Set("Cookie", s)
				} else {
					req.Header.Del("Cookie")
				}
				jarMu.Unlock()
				return nil
			}
		}
		client = stdClient
	}

	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	for k, value := range opts.Headers {
		if strings.EqualFold(k, "Host") {
			// Go 写请求使用 req.Host，Header 里的 Host 会被忽略。
			req.Host = value
			continue
		}
		req.Header.Set(k, value)
	}
	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}
	if cookieStr != "" {
		req.Header.Set("Cookie", cookieStr)
	}
	if fpJar != nil && req.Header.Get("Accept-Encoding") == "" {
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	}

	httpResp, err := client.Do(req)
	elapsed := time.Since(startTime).Milliseconds()
	if elapsed <= 0 {
		elapsed = 1 // 亚毫秒本机请求仍记 1ms，避免 GetElapsedMs 为 0
	}
	if err != nil {
		allCookie := cookieMapToString(jar)
		if fpJar != nil {
			allCookie = fpJar.String()
		}
		return &Response{
			useProxy:  proxy,
			elapsedMs: elapsed,
			allCookie: allCookie,
		}, err
	}
	defer httpResp.Body.Close()
	payload, readErr := io.ReadAll(io.LimitReader(httpResp.Body, 32<<20))
	if readErr != nil {
		err = readErr
	}
	payload, charset := decodeBody(httpResp.Header.Get("Content-Type"), httpResp.Header.Get("Content-Encoding"), payload)

	setCookieMap := cookiesFromResponse(httpResp.Header)
	setCookieStr := cookieMapToString(setCookieMap)
	all := merged
	if mergeCookie {
		switch {
		case fpJar != nil:
			all = fpJar.snapshot()
		case opts.NoRedirect:
			all = cloneCookieMap(merged)
			mergeCookies(all, setCookieMap)
			mergeCookies(setAccum, setCookieMap)
		default:
			jarMu.Lock()
			all = jar
			jarMu.Unlock()
		}
		if session != nil {
			toMerge := cloneCookieMap(reqCookies)
			var dels []string
			if fpJar != nil {
				set, del := fpJar.takeIncoming()
				mergeCookies(toMerge, set)
				dels = del
			} else {
				jarMu.Lock()
				mergeCookies(toMerge, setAccum)
				jarMu.Unlock()
			}
			session.mu.Lock()
			if session.Cookie == nil {
				session.Cookie = make(map[string]string)
			}
			mergeCookies(session.Cookie, toMerge)
			for _, k := range dels {
				delete(session.Cookie, k)
			}
			all = cloneCookieMap(session.Cookie)
			session.mu.Unlock()
		}
	}

	redirect := ""
	if opts.NoRedirect {
		redirect = parseRedirect(httpResp)
	}

	result := &Response{
		statusCode:  httpResp.StatusCode,
		body:        payload,
		redirectURL: redirect,
		setCookie:   setCookieStr,
		allCookie:   cookieMapToString(all),
		headers:     httpResp.Header.Clone(),
		useProxy:    proxy,
		elapsedMs:   elapsed,
		charset:     charset,
	}
	if err != nil {
		return result, err
	}
	if isRetryableStatus(httpResp.StatusCode) {
		return result, errors.New("HTTP状态码可重试: " + httpResp.Status)
	}
	return result, nil
}

// roundTripFunc 将函数适配为 RoundTripper（用于重定向过程中维护 Cookie）。
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip 直接调用被包装的函数，满足 http.RoundTripper 接口。
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func parseRedirect(resp *http.Response) string {
	location := resp.Header.Get("Location")
	if location == "" {
		return ""
	}
	ref, err := url.Parse(location)
	if err != nil {
		return location
	}
	if ref.IsAbs() {
		return ref.String()
	}
	if resp.Request != nil && resp.Request.URL != nil {
		return resp.Request.URL.ResolveReference(ref).String()
	}
	return location
}

func isRetryableStatus(code int) bool {
	// 500 常见于坏代理/上游瞬断（如 "Internal Server Error"），与 502/503/504 一样可换 IP 重试。
	return code == 500 || code == 502 || code == 503 || code == 504
}

func isRetryable(err error, resp *Response, ctx context.Context) bool {
	if err == nil {
		return false
	}
	// 父上下文已取消/超时：不再重试（避免 deadline exceeded 关键字误伤）。
	if ctx != nil && ctx.Err() != nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if resp != nil && isRetryableStatus(resp.statusCode) {
		return true
	}
	msg := strings.ToLower(err.Error())
	keyword := []string{
		"timeout", "timed out", "deadline exceeded",
		"connection refused", "connection reset", "i/o timeout",
		"proxy", "eof", "broken pipe", "tls", "handshake",
		"temporary", "unavailable", "可重试",
		"internal server error", "bad gateway", "service unavailable", "gateway timeout",
	}
	for _, k := range keyword {
		if strings.Contains(msg, k) {
			return true
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout() || netErr.Temporary()
	}
	return false
}

// retryDelay 计算第 attempt 次失败后的等待时长（指数退避，封顶 2s）。
// backoffMs：0=默认 200；<0=零间隔；>0=基数毫秒。
func retryDelay(attempt, backoffMs int) time.Duration {
	if backoffMs < 0 {
		return 0
	}
	base := backoffMs
	if base == 0 {
		base = 200
	}
	shift := attempt - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 4 {
		shift = 4
	}
	d := time.Duration(base) * time.Millisecond << uint(shift)
	const maxDelay = 2 * time.Second
	if d > maxDelay {
		return maxDelay
	}
	return d
}

// waitBeforeRetry 在重试前等待；父 ctx 取消则立即返回。
func waitBeforeRetry(ctx context.Context, attempt, backoffMs int) error {
	d := retryDelay(attempt, backoffMs)
	if d <= 0 {
		if ctx != nil {
			return ctx.Err()
		}
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
