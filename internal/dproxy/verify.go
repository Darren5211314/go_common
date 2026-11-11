package dproxy

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	xproxy "golang.org/x/net/proxy"
)

func verifyProxy(ctx context.Context, proxyURL, verifyURL string, timeout time.Duration) error {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: timeout}
	transport := &http.Transport{
		DisableKeepAlives: true,
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		transport.Proxy = http.ProxyURL(u)
	case "socks5", "socks5h":
		dial, err := newSOCKS5Dialer(u)
		if err != nil {
			return err
		}
		transport.DialContext = wrapSOCKS5Dial(dial)
	default:
		return fmt.Errorf("不支持的协议: %s", u.Scheme)
	}
	client.Transport = transport

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, verifyURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("验证地址返回状态码 %d", resp.StatusCode)
	}
	return nil
}

func newSOCKS5Dialer(u *url.URL) (xproxy.Dialer, error) {
	var auth *xproxy.Auth
	if u.User != nil {
		password, _ := u.User.Password()
		auth = &xproxy.Auth{User: u.User.Username(), Password: password}
	}
	return xproxy.SOCKS5("tcp", u.Host, auth, xproxy.Direct)
}

// wrapSOCKS5Dial 返回能响应 ctx 取消的拨号函数；SOCKS5 拨号器本身支持时直接复用。
func wrapSOCKS5Dial(dial xproxy.Dialer) func(ctx context.Context, network, address string) (net.Conn, error) {
	if contextDialer, ok := dial.(xproxy.ContextDialer); ok {
		return contextDialer.DialContext
	}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		type dialResult struct {
			conn net.Conn
			err  error
		}
		resultCh := make(chan dialResult, 1)
		go func() {
			conn, err := dial.Dial(network, address)
			resultCh <- dialResult{conn: conn, err: err}
		}()
		select {
		case <-ctx.Done():
			go func() {
				result := <-resultCh
				if result.conn != nil {
					_ = result.conn.Close()
				}
			}()
			return nil, ctx.Err()
		case result := <-resultCh:
			if err := ctx.Err(); err != nil {
				if result.conn != nil {
					_ = result.conn.Close()
				}
				return nil, err
			}
			return result.conn, result.err
		}
	}
}
