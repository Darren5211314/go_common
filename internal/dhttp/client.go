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
	// ErrProxyRequired 代理模式要求使用代理，但当前没有可用代理（未启动池且未填手动代理）。
	ErrProxyRequired = errors.New("要求使用代理，但当前没有可用代理")
	// ErrProxyAddrEmpty 代理模式为 manual 但未填写代理地址。
	ErrProxyAddrEmpty = errors.New("代理模式为 manual，但未填写代理地址")

	defaultClientOnce sync.Once
	defaultClientInst *Client
)

// 代理模式：显式表达“必须直连 / 有则用 / 必须用 / 指定代理”，避免布尔开关的歧义。
const (
	ProxyDirect   = "direct"   // 强制直连
	ProxyAuto     = "auto"     // 有代理走代理，没有则直连
	ProxyRequired = "required" // 必须有代理，拿不到直接报错
	ProxyManual   = "manual"   // 使用 Proxy 指定的代理
)

// 代理池 最小接口，避免强耦合具体类型。
type proxyPool interface {
	GetProxy(waitTime int) (string, error)
}

// SendOptions 可选请求参数；未填字段用零值默认。
type SendOptions struct {
	Context          context.Context   // 控制请求生命周期；nil=context.Background()
	Data             any               // 发送体；nil/空串=无 body；[]byte/string 原样；map[string]string=表单。默认 nil
	Cookie           string            // 额外 Cookie；空=不加。支持 a=1; b=2 与 a=1&b=2。默认 ""
	Headers          map[string]string // 协议头；nil=无额外头。默认 nil
	NoRedirect       bool              // true=禁止跟随重定向；false=跟随。默认 false
	UseProxy         bool              // 兼容字段：false=强制直连；true=有代理用代理、无代理直连（同 auto）。默认 false
	ProxyMode        string            // 显式代理模式：direct / auto / required / manual；非空时优先于 UseProxy
	Proxy            string            // 手动代理 URL；ProxyMode=manual 时必填。默认 ""
	MaxRetries       int               // 最大尝试次数（含首次）；<=0 用内置默认 3；=1 表示不重试。默认 0→3
	Timeout          int               // 超时秒；<=0 用内置默认 10。默认 0→10
	CloseMergeCookie bool              // false=自动合并 Cookie；true=关闭合并。默认 false
	Fingerprint      any               // TLS 指纹；nil/""=普通 net/http；string=内置名；*TLSProfile=自定义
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

// Send 单次请求（无会话粘性）。
// UseProxy=false 强制直连；=true 且 Proxy 非空 用手动代理；=true 且 Proxy 空 则粘性/池/直连。
func (c *Client) Send(method, url string, opts ...SendOptions) (*Response, error) {
	return c.sendInternal(nil, method, url, normalizeOptions(opts))
}

// SendContext 带 context 发送单次请求；ctx 取消会中止请求。
func (c *Client) SendContext(ctx context.Context, method, url string, opts ...SendOptions) (*Response, error) {
	options := normalizeOptions(opts)
	options.Context = ctx
	return c.sendInternal(nil, method, url, options)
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

	var lastErr error
	var lastResp *Response
	curProxy := ""

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		selected, fromManual, pickErr := c.pickProxy(session, mode, manualProxy, pool, curProxy, timeoutSec)
		if pickErr != nil {
			lastErr = pickErr
			// 配置性错误重试也不会恢复，直接结束
			if errors.Is(pickErr, ErrProxyRequired) || errors.Is(pickErr, ErrProxyAddrEmpty) {
				break
			}
			continue
		}
		curProxy = selected

		resp, err := c.doOnce(ctx, session, method, url, opts, timeout, mergeCookie, selected)
		lastResp = resp
		lastErr = err

		if err == nil {
			// 仅池/粘性成功才写会话粘性；手动不污染粘性
			if session != nil && selected != "" && !fromManual {
				session.mu.Lock()
				session.stickyProxy = selected
				session.mu.Unlock()
			}
			return resp, nil
		}

		if !isRetryable(err, resp) || attempt >= maxAttempts {
			break
		}
		if fromManual {
			// 手动失败重试：仍用同一手动
			curProxy = manualProxy
			continue
		}
		// 池/粘性失败：清空粘性，换新 IP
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

// resolveProxyMode 归一化代理模式；ProxyMode 为空时按 UseProxy/Proxy 推断旧行为。
func resolveProxyMode(opts SendOptions) string {
	switch strings.ToLower(strings.TrimSpace(opts.ProxyMode)) {
	case ProxyDirect:
		return ProxyDirect
	case ProxyAuto:
		return ProxyAuto
	case ProxyRequired:
		return ProxyRequired
	case ProxyManual:
		return ProxyManual
	}
	if !opts.UseProxy {
		return ProxyDirect
	}
	if strings.TrimSpace(opts.Proxy) != "" {
		return ProxyManual
	}
	return ProxyAuto
}

// 选择代理 返回 (代理URL, 是否来自手动, error)。
func (c *Client) pickProxy(session *Session, mode, manualProxy string, pool proxyPool, curProxy string, timeoutSec int) (string, bool, error) {
	switch mode {
	case ProxyDirect:
		return "", false, nil
	case ProxyManual:
		return manualProxy, true, nil
	}
	if curProxy != "" {
		return curProxy, false, nil
	}
	if session != nil {
		session.mu.Lock()
		sticky := session.stickyProxy
		session.mu.Unlock()
		if sticky != "" {
			return sticky, false, nil
		}
	}
	if pool == nil {
		if mode == ProxyRequired {
			return "", false, ErrProxyRequired
		}
		return "", false, nil // auto 无池则直连
	}
	wait := timeoutSec
	if wait <= 0 {
		wait = 5
	}
	got, err := pool.GetProxy(wait)
	if err != nil {
		return "", false, err
	}
	if got == "" && mode == ProxyRequired {
		return "", false, ErrProxyRequired
	}
	return got, false, nil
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

	fpProfile, err := normalizeTLSProfile(opts.Fingerprint)
	if err != nil {
		return nil, err
	}
	var fpJar *simpleJar
	var client doer
	var jarMu sync.Mutex

	if fpProfile != nil {
		fpJar = newSimpleJar(cookieStr)
		fpClient, err := newFingerprintClient(fpProfile, timeout, proxy, fpJar, opts.NoRedirect)
		if err != nil {
			return nil, err
		}
		client = fpClient
	} else {
		var transport http.RoundTripper
		if strings.TrimSpace(proxy) == "" {
			transport = directTransport()
		} else {
			proxyTransport, err := newProxyTransport(proxy)
			if err != nil {
				return nil, err
			}
			transport = proxyTransport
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
					jarMu.Lock()
					jar = mergeCookieMaps(jar, cookiesFromResponse(resp.Header))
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
		default:
			jarMu.Lock()
			all = jar
			jarMu.Unlock()
		}
		if session != nil {
			session.mu.Lock()
			session.Cookie = all
			session.mu.Unlock()
		}
	}

	redirect := ""
	if opts.NoRedirect {
		redirect = parseRedirect(httpResp)
	} else if httpResp.Request != nil && httpResp.Request.URL != nil {
		redirect = httpResp.Request.URL.String()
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
	return code == 502 || code == 503 || code == 504
}

func isRetryable(err error, resp *Response) bool {
	if err == nil {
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
