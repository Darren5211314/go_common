package dhttp

import "testing"

func TestGetBodyLazyCache(t *testing.T) {
	r := &Response{body: []byte("hello")}
	a := r.GetBody()
	b := r.GetBody()
	if a != "hello" || b != "hello" {
		t.Fatalf("GetBody=%q/%q", a, b)
	}
	if !r.bodyStrOK || r.bodyStr != "hello" {
		t.Fatalf("未缓存: ok=%v str=%q", r.bodyStrOK, r.bodyStr)
	}
}

func TestGetBodyEmptyCached(t *testing.T) {
	r := &Response{body: nil}
	if r.GetBody() != "" {
		t.Fatal("空 body 应返回空串")
	}
	if !r.bodyStrOK {
		t.Fatal("空 body 也应标记已缓存")
	}
	if r.GetBody() != "" {
		t.Fatal("二次 GetBody 仍应为空")
	}
}

func TestGetBytesUnchanged(t *testing.T) {
	raw := []byte("x")
	r := &Response{body: raw}
	if got := r.GetBytes(); string(got) != "x" || &got[0] != &raw[0] {
		t.Fatal("GetBytes 应返回同一底层切片")
	}
}
