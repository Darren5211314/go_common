package dhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeadersHostSetsRequestHost(t *testing.T) {
	var sawHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawHost = r.Host
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)

	resp, err := HTTPNS{}.Send("GET", srv.URL+"/", SendOptions{
		ProxyMode:  ProxyDirect,
		MaxRetries: 1,
		Timeout:    5,
		Headers: map[string]string{
			"Host": "custom.example",
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if resp.GetStatusCode() != http.StatusOK {
		t.Fatalf("status=%d", resp.GetStatusCode())
	}
	if sawHost != "custom.example" {
		t.Fatalf("Host=%q want custom.example", sawHost)
	}
}
