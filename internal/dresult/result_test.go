package dresult

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestOK(t *testing.T) {
	r := OK("hello")
	if !r.IsOK() || r.IsFail() {
		t.Fatalf("expected OK, got code=%d", r.Code)
	}
	if r.Code != CodeOK || r.Msg != "ok" || r.Data != "hello" {
		t.Fatalf("unexpected: %+v", r)
	}
	data, ok := r.Get()
	if !ok || data != "hello" {
		t.Fatalf("Get: %v %v", data, ok)
	}
	if r.Err() != nil {
		t.Fatalf("Err should be nil")
	}
	if r.Must() != "hello" {
		t.Fatalf("Must mismatch")
	}
}

func TestOKMsg(t *testing.T) {
	r := OKMsg("创建成功", 1)
	if r.Msg != "创建成功" || r.Data != 1 || !r.IsOK() {
		t.Fatalf("unexpected: %+v", r)
	}
	r2 := OKMsg("", true)
	if r2.Msg != "ok" {
		t.Fatalf("empty msg should default to ok, got %q", r2.Msg)
	}
}

func TestOf(t *testing.T) {
	r := Of(200, "ok", "x")
	if !r.IsOK() || r.Data != "x" {
		t.Fatalf("Of success: %+v", r)
	}
	cause := errors.New("root")
	r2 := Of(1001, "余额不足", 0, cause)
	if r2.IsOK() || r2.Code != 1001 || r2.Err() != cause {
		t.Fatalf("Of fail: %+v err=%v", r2, r2.Err())
	}
}

func TestFail(t *testing.T) {
	cause := errors.New("net")
	r := Fail[string](1001, "余额不足", cause)
	if r.IsOK() || !r.IsFail() {
		t.Fatalf("expected fail")
	}
	if r.Code != 1001 || r.Msg != "余额不足" || r.Data != "" {
		t.Fatalf("unexpected: %+v", r)
	}
	if r.Err() != cause {
		t.Fatalf("Err should be cause, got %v", r.Err())
	}
	if _, ok := r.Get(); ok {
		t.Fatalf("Get should be false")
	}
}

func TestFailDataAndCodeGuard(t *testing.T) {
	r := FailData(CodeOK, "", map[string]int{"a": 1})
	if r.Code != 1 {
		t.Fatalf("code 200 should coerce to 1, got %d", r.Code)
	}
	if r.Msg != "fail" {
		t.Fatalf("empty msg should default to fail, got %q", r.Msg)
	}
	if r.Data["a"] != 1 {
		t.Fatalf("data lost: %+v", r.Data)
	}
}

func TestFromErr(t *testing.T) {
	ok := FromErr[int](nil)
	if !ok.IsOK() || ok.Data != 0 {
		t.Fatalf("nil err should be OK zero: %+v", ok)
	}
	cause := errors.New("boom")
	r := FromErr[int](cause)
	if r.Code != 1 || r.Msg != "boom" || r.Err() != cause {
		t.Fatalf("unexpected: %+v err=%v", r, r.Err())
	}
}

func TestErrGenerated(t *testing.T) {
	r := Fail[int](9, "x")
	err := r.Err()
	if err == nil || !strings.Contains(err.Error(), "code=9") {
		t.Fatalf("generated err: %v", err)
	}
}

func TestJSON(t *testing.T) {
	r := OK(map[string]any{"n": 1})
	s := r.JSON()
	if !strings.Contains(s, `"code":200`) || !strings.Contains(s, `"msg":"ok"`) {
		t.Fatalf("JSON unexpected: %s", s)
	}
	if strings.Contains(s, `"err"`) {
		t.Fatalf("internal err must not serialize: %s", s)
	}
	var decoded Result[map[string]any]
	if err := json.Unmarshal([]byte(s), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Data["n"].(float64) != 1 {
		t.Fatalf("roundtrip: %+v", decoded.Data)
	}

	fail := Fail[string](1, "x", errors.New("secret"))
	fs := fail.JSON()
	if strings.Contains(fs, "secret") {
		t.Fatalf("cause must not appear in JSON: %s", fs)
	}
	// omitempty: zero string data omitted
	if strings.Contains(fs, `"data"`) {
		t.Fatalf("empty data should omit: %s", fs)
	}

	pretty := r.PrettyJSON()
	if !strings.Contains(pretty, "\n") {
		t.Fatalf("PrettyJSON should indent: %q", pretty)
	}
	if r.String() != s {
		t.Fatalf("String should equal JSON")
	}
}

func TestMustPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatalf("Must should panic on fail")
		}
	}()
	_ = Fail[int](1, "x").Must()
}
