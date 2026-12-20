package dhttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsRetryableSkipsParentContextDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := errors.New("Get \"http://x\": context deadline exceeded")
	if isRetryable(err, nil, ctx) {
		t.Fatal("parent ctx done should not be retryable")
	}
	if isRetryable(context.Canceled, nil, context.Background()) {
		t.Fatal("Canceled should not be retryable")
	}
	// 父 ctx 仍活着时，Client.Timeout 类 deadline 仍可重试。
	if !isRetryable(err, nil, context.Background()) {
		t.Fatal("client timeout with live parent should be retryable")
	}
}

func TestIsRetryableInternalServerError(t *testing.T) {
	if !isRetryableStatus(500) {
		t.Fatal("HTTP 500 should be retryable")
	}
	err := errors.New(`Post "https://sdk.reg.163.com/x": Internal Server Error`)
	if !isRetryable(err, nil, context.Background()) {
		t.Fatal("Internal Server Error text should be retryable")
	}
	resp500 := &Response{statusCode: 500}
	if !isRetryable(errors.New("HTTP状态码可重试: 500 Internal Server Error"), resp500, context.Background()) {
		t.Fatal("status 500 response should be retryable")
	}
}

func TestRetryDelayBackoff(t *testing.T) {
	if got := retryDelay(1, -1); got != 0 {
		t.Fatalf("negative backoff=%v", got)
	}
	if got := retryDelay(1, 0); got != 200*time.Millisecond {
		t.Fatalf("default attempt1=%v", got)
	}
	if got := retryDelay(2, 0); got != 400*time.Millisecond {
		t.Fatalf("default attempt2=%v", got)
	}
	if got := retryDelay(1, 50); got != 50*time.Millisecond {
		t.Fatalf("custom=%v", got)
	}
	if got := retryDelay(10, 200); got != 2*time.Second {
		t.Fatalf("cap=%v", got)
	}
}

func TestSendNoRetryWhenParentContextExpired(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cli := newClient()
	_, err := cli.Send("GET", srv.URL, SendOptions{
		Context:        ctx,
		ProxyMode:      ProxyDirect,
		MaxRetries:     3,
		RetryBackoffMs: -1,
		Timeout:        5,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("expired parent must not hit server, hits=%d", hits.Load())
	}
}

func TestSendRetryRespectsBackoff(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)

	cli := newClient()
	start := time.Now()
	resp, err := cli.Send("GET", srv.URL, SendOptions{
		ProxyMode:      ProxyDirect,
		MaxRetries:     3,
		RetryBackoffMs: 80,
		Timeout:        5,
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetStatusCode() != 200 {
		t.Fatalf("status=%d", resp.GetStatusCode())
	}
	if n.Load() != 2 {
		t.Fatalf("hits=%d", n.Load())
	}
	if elapsed < 70*time.Millisecond {
		t.Fatalf("expected backoff delay, elapsed=%v", elapsed)
	}
}

func TestSendStopsRetryWhenContextCancelsDuringBackoff(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cli := newClient()
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	_, err := cli.Send("GET", srv.URL, SendOptions{
		Context:        ctx,
		ProxyMode:      ProxyDirect,
		MaxRetries:     5,
		RetryBackoffMs: 500,
		Timeout:        5,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("should stop after first failure during backoff, hits=%d", hits.Load())
	}
}
