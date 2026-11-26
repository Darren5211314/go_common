package dhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetLocationRedirectSemantics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/final", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/final", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	startURL := srv.URL + "/start"
	finalURL := srv.URL + "/final"
	httpNS := HTTPNS{}

	blocked, err := httpNS.Send("GET", startURL, SendOptions{
		NoRedirect: true,
		ProxyMode:  ProxyDirect,
		MaxRetries: 1,
		Timeout:    5,
	})
	if err != nil {
		t.Fatalf("NoRedirect send: %v", err)
	}
	if blocked.GetStatusCode() != http.StatusFound {
		t.Fatalf("NoRedirect status=%d", blocked.GetStatusCode())
	}
	if got := blocked.GetLocation(); got != finalURL {
		t.Fatalf("NoRedirect GetLocation=%q want %q", got, finalURL)
	}

	followed, err := httpNS.Send("GET", startURL, SendOptions{
		NoRedirect: false,
		ProxyMode:  ProxyDirect,
		MaxRetries: 1,
		Timeout:    5,
	})
	if err != nil {
		t.Fatalf("follow send: %v", err)
	}
	if followed.GetStatusCode() != http.StatusOK {
		t.Fatalf("follow status=%d", followed.GetStatusCode())
	}
	if got := followed.GetLocation(); got != "" {
		t.Fatalf("follow GetLocation=%q want empty", got)
	}
	if body := followed.GetBody(); body != "ok" {
		t.Fatalf("follow body=%q", body)
	}
}
