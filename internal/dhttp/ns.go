package dhttp

import "context"

// HTTPNS HTTP 命名空间：Send / NewSession / SetProxyPool（共用默认客户端）。
type HTTPNS struct{}

// Send 使用默认客户端发送；选项可省略（超时/重试未填则用内置默认 10s / 3 次）。
func (HTTPNS) Send(method, url string, opts ...SendOptions) (*Response, error) {
	return defaultClient().Send(method, url, opts...)
}

// SendContext 带 context 发送；ctx 取消会中止请求。
func (HTTPNS) SendContext(ctx context.Context, method, url string, opts ...SendOptions) (*Response, error) {
	return defaultClient().SendContext(ctx, method, url, opts...)
}

// SetProxyPool 配置默认客户端的代理池。
func (HTTPNS) SetProxyPool(pool proxyPool) {
	defaultClient().SetProxyPool(pool)
}

// NewSession 基于默认客户端创建会话。
func (HTTPNS) NewSession() *Session {
	return defaultClient().NewSession()
}

// TLSNS TLS 指纹命名空间。
type TLSNS struct{}

// Profiles 返回全部内置指纹名（如 chrome_133 / firefox_120 / safari_16_0）。
func (TLSNS) Profiles() []string {
	return TLSProfileNames()
}

// Default 返回默认指纹名（当前版本可用的 Chrome 指纹）。
func (TLSNS) Default() string {
	return defaultProfileName()
}
