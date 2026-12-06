package dhttp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type mockPool struct {
	mu      sync.Mutex
	urls    []string
	delay   time.Duration
	fails   int // 前 N 次 GetProxy 失败
	calls   int
	removed []string
}

func (p *mockPool) GetProxy(waitTime int) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.delay > 0 {
		time.Sleep(p.delay)
	}
	if p.fails > 0 {
		p.fails--
		return "", errors.New("pool empty temporary")
	}
	if len(p.urls) == 0 {
		return "", errors.New("no proxy")
	}
	u := p.urls[0]
	if len(p.urls) > 1 {
		p.urls = p.urls[1:]
	}
	return u, nil
}

func (p *mockPool) Remove(proxy string) {
	p.mu.Lock()
	p.removed = append(p.removed, proxy)
	p.mu.Unlock()
}

func TestOnProgressGetProxyWaitMs(t *testing.T) {
	// 假代理地址会在 send 阶段连不上；本测只验证取池进度与 ProxyWaitMs。
	pool := &mockPool{urls: []string{"http://127.0.0.1:1"}, delay: 25 * time.Millisecond}
	cli := newClient()
	cli.SetProxyPool(pool)

	var phases []string
	var sendWait int64
	_, _ = cli.Send("GET", "http://127.0.0.1:1/", SendOptions{
		ProxyMode:  ProxyViaPool,
		MaxRetries: 1,
		Timeout:    2,
		OnProgress: func(p RequestProgress) {
			phases = append(phases, p.Phase)
			if p.Phase == "send" {
				sendWait = p.ProxyWaitMs
			}
		},
	})
	if len(phases) < 2 || phases[0] != "get_proxy" || phases[1] != "send" {
		t.Fatalf("phases=%v", phases)
	}
	if sendWait <= 0 {
		t.Fatalf("期望 ProxyWaitMs>0，得到 %d", sendWait)
	}
	if phases[len(phases)-1] != "done" {
		t.Fatalf("末尾应为 done，phases=%v", phases)
	}
}

func TestOnProgressRetryAfter502(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)

	cli := newClient()
	var phases []string
	var retryStatus int
	var retryElapsed int64
	resp, err := cli.Send("GET", srv.URL, SendOptions{
		ProxyMode:      ProxyDirect,
		MaxRetries:     3,
		RetryBackoffMs: -1, // 本用例只验进度相位，跳过退避
		Timeout:        5,
		OnProgress: func(p RequestProgress) {
			phases = append(phases, p.Phase)
			if p.Phase == "retry" {
				retryStatus = p.StatusCode
				retryElapsed = p.ElapsedMs
			}
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if resp.GetStatusCode() != 200 {
		t.Fatalf("status=%d", resp.GetStatusCode())
	}
	// direct: send -> retry -> send -> done（无 get_proxy）
	wantHas := map[string]bool{"send": false, "retry": false, "done": false}
	for _, p := range phases {
		wantHas[p] = true
		if p == "get_proxy" {
			t.Fatalf("直连不应出现 get_proxy: %v", phases)
		}
	}
	if !wantHas["send"] || !wantHas["retry"] || !wantHas["done"] {
		t.Fatalf("phases=%v", phases)
	}
	if retryStatus != 502 {
		t.Fatalf("retry StatusCode=%d", retryStatus)
	}
	if retryElapsed <= 0 {
		t.Fatalf("retry ElapsedMs=%d", retryElapsed)
	}
}

func TestOnProgressPoolRetryFetchesAgain(t *testing.T) {
	pool := &mockPool{urls: []string{"http://127.0.0.1:1", "http://127.0.0.1:2"}}
	cli := newClient()
	cli.SetProxyPool(pool)

	var getProxyN int
	_, _ = cli.Send("GET", "http://example.invalid/", SendOptions{
		ProxyMode:      ProxyViaPool,
		MaxRetries:     2,
		RetryBackoffMs: -1,
		Timeout:        2,
		OnProgress: func(p RequestProgress) {
			if p.Phase == "get_proxy" {
				getProxyN++
			}
		},
	})
	if getProxyN < 2 {
		t.Fatalf("池失败重试应再次 get_proxy，得到 %d", getProxyN)
	}
}

func TestOnProgressNilNoPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	cli := newClient()
	_, err := cli.Send("GET", srv.URL, SendOptions{ProxyMode: ProxyDirect, MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}
}
