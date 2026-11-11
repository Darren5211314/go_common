package dhttp

import "testing"

func TestParseCookieString(t *testing.T) {
	got := parseCookieString(" a=1; b=2 ; c= ; =3; d")
	if len(got) != 2 || got["a"] != "1" || got["b"] != "2" {
		t.Fatalf("parse=%v", got)
	}

	amp := parseCookieString("x=9&y=8")
	if amp["x"] != "9" || amp["y"] != "8" {
		t.Fatalf("amp parse=%v", amp)
	}
}

func TestMergeAndClone(t *testing.T) {
	dst := map[string]string{"a": "1"}
	mergeCookies(dst, map[string]string{"a": "", "b": "2", "c": " "})
	if dst["a"] != "1" || dst["b"] != "2" {
		t.Fatalf("merge=%v", dst)
	}
	if _, exists := dst["c"]; exists {
		t.Fatal("空值不应写入")
	}

	clone := cloneCookieMap(dst)
	clone["a"] = "changed"
	if dst["a"] != "1" {
		t.Fatal("clone 不应影响原 map")
	}
}

func TestCookieMapToString(t *testing.T) {
	text := cookieMapToString(map[string]string{"a": "1", "b": "2"})
	if text != "a=1; b=2" && text != "b=2; a=1" {
		t.Fatalf("string=%q", text)
	}
}
