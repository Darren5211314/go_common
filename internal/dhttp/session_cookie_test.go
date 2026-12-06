package dhttp

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestSessionCookieMergeNotReplace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a":
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "AAA"})
		case "/b":
			http.SetCookie(w, &http.Cookie{Name: "theme", Value: "dark"})
		default:
			w.WriteHeader(200)
		}
	}))
	t.Cleanup(srv.Close)

	cli := newClient()
	sess := cli.NewSession()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := sess.Send("GET", srv.URL+"/a", SendOptions{ProxyMode: ProxyDirect, MaxRetries: 1})
		if err != nil {
			t.Errorf("a: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		_, err := sess.Send("GET", srv.URL+"/b", SendOptions{ProxyMode: ProxyDirect, MaxRetries: 1})
		if err != nil {
			t.Errorf("b: %v", err)
		}
	}()
	wg.Wait()

	sess.mu.Lock()
	got := cloneCookieMap(sess.Cookie)
	sess.mu.Unlock()
	if got["sid"] != "AAA" || got["theme"] != "dark" {
		t.Fatalf("并发写回应变 merge，得到 %#v", got)
	}
}

func TestSessionCookieKeepsOptsCookie(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	t.Cleanup(srv.Close)

	cli := newClient()
	sess := cli.NewSession()
	sess.SetCookie("a=1")
	_, err := sess.Send("GET", srv.URL, SendOptions{
		ProxyMode:  ProxyDirect,
		MaxRetries: 1,
		Cookie:     "b=2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.Cookie["a"] != "1" || sess.Cookie["b"] != "2" {
		t.Fatalf("opts.Cookie 应写入会话: %#v", sess.Cookie)
	}
}

func TestSetCookieStillReplaces(t *testing.T) {
	cli := newClient()
	sess := cli.NewSession()
	sess.SetCookie("a=1; b=2")
	sess.SetCookie("c=3")
	if len(sess.Cookie) != 1 || sess.Cookie["c"] != "3" {
		t.Fatalf("SetCookie 应整表覆盖: %#v", sess.Cookie)
	}
}
