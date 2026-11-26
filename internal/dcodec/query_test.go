package dcodec

import "testing"

func TestQuerySetDefault(t *testing.T) {
	q := NewQuery()
	q.SetDefault("api", "getPhone", "")
	q.SetDefault("phone", "", "")
	q.SetDefault("isp", 0, 0)
	q.SetDefault("isp2", 1, 0)
	q.SetDefault("author", "", "darren5210")
	q.SetDefault("uid", "abc", "def")

	v := q.Values()
	if v.Get("api") != "getPhone" {
		t.Fatalf("api=%q", v.Get("api"))
	}
	if _, ok := v["phone"]; ok {
		t.Fatalf("empty phone should skip")
	}
	if _, ok := v["isp"]; ok {
		t.Fatalf("isp<=0 should skip")
	}
	if v.Get("isp2") != "1" {
		t.Fatalf("isp2=%q", v.Get("isp2"))
	}
	if v.Get("author") != "darren5210" {
		t.Fatalf("author=%q", v.Get("author"))
	}
	if v.Get("uid") != "abc" {
		t.Fatalf("uid=%q", v.Get("uid"))
	}
}

func TestQueryUnsupportedType(t *testing.T) {
	q := NewQuery()
	q.SetDefault("x", true, false)
	if len(q.Values()) != 0 {
		t.Fatalf("unsupported type should skip: %v", q.Values())
	}
}
