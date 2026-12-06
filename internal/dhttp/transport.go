package dhttp

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	xproxy "golang.org/x/net/proxy"
)

var (
	directOnce    sync.Once
	directTripper *http.Transport

	proxyTransportCache sync.Map // proxyURL → *http.Transport
)

// 取直连传输 返回可 KeepAlive 复用的共享 Transport（无代理）。
func directTransport() *http.Transport {
	directOnce.Do(func() {
		directTripper = &http.Transport{
			Proxy:                 nil,
			DisableKeepAlives:     false,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}
	})
	return directTripper
}

// 取代理传输：按代理 URL 缓存并可 KeepAlive，避免同代理每次 TCP/TLS 全握手。
// 不同代理使用不同 Transport，不会串代理粘连。
func proxyTransport(proxyURL string) (*http.Transport, error) {
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return nil, fmt.Errorf("代理URL为空")
	}
	if cached, ok := proxyTransportCache.Load(proxyURL); ok {
		return cached.(*http.Transport), nil
	}
	transport, err := newProxyTransport(proxyURL)
	if err != nil {
		return nil, err
	}
	actual, loaded := proxyTransportCache.LoadOrStore(proxyURL, transport)
	if loaded {
		// 竞态下已有缓存：关掉刚建的，用已有的。
		transport.CloseIdleConnections()
		return actual.(*http.Transport), nil
	}
	return transport, nil
}

// 新建代理传输（供缓存未命中时调用）。
func newProxyTransport(proxyURL string) (*http.Transport, error) {
	transport := &http.Transport{
		DisableKeepAlives:     false,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		Proxy:                 nil,
	}
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return nil, fmt.Errorf("代理URL为空")
	}
	u, err := url.Parse(proxyURL)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		transport.Proxy = http.ProxyURL(u)
	case "socks5", "socks5h":
		dial, err := newSOCKS5Dialer(u)
		if err != nil {
			return nil, err
		}
		transport.DialContext = wrapSOCKS5Dialer(dial)
	default:
		return nil, fmt.Errorf("不支持的代理协议: %s", u.Scheme)
	}
	return transport, nil
}

func wrapSOCKS5Dialer(dial xproxy.Dialer) func(ctx context.Context, network, address string) (net.Conn, error) {
	// x/net/proxy 的 SOCKS5 拨号器本身实现了 DialContext，直接复用可让超时/取消真正生效。
	if contextDialer, ok := dial.(xproxy.ContextDialer); ok {
		return contextDialer.DialContext
	}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		type dialResult struct {
			conn net.Conn
			err  error
		}
		typedResult := make(chan dialResult, 1)
		go func() {
			conn, err := dial.Dial(network, address)
			typedResult <- dialResult{conn: conn, err: err}
		}()
		select {
		case <-ctx.Done():
			go func() {
				result := <-typedResult
				if result.conn != nil {
					_ = result.conn.Close()
				}
			}()
			return nil, ctx.Err()
		case result := <-typedResult:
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

func newSOCKS5Dialer(u *url.URL) (xproxy.Dialer, error) {
	var auth *xproxy.Auth
	if u.User != nil {
		password, _ := u.User.Password()
		auth = &xproxy.Auth{User: u.User.Username(), Password: password}
	}
	return xproxy.SOCKS5("tcp", u.Host, auth, xproxy.Direct)
}
