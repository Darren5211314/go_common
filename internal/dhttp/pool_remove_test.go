package dhttp

import (
	"testing"
)

func TestViaPoolFailureCallsRemove(t *testing.T) {
	pool := &mockPool{urls: []string{"http://127.0.0.1:1", "http://127.0.0.1:2"}}
	cli := newClient()
	cli.SetProxyPool(pool)

	_, _ = cli.Send("GET", "http://example.invalid/", SendOptions{
		ProxyMode:      ProxyViaPool,
		MaxRetries:     2,
		RetryBackoffMs: -1,
		Timeout:        2,
	})

	pool.mu.Lock()
	defer pool.mu.Unlock()
	if len(pool.removed) == 0 {
		t.Fatal("ViaPool failure should call Remove")
	}
	for _, u := range pool.removed {
		if u == "" {
			t.Fatal("Remove got empty proxy")
		}
	}
}
