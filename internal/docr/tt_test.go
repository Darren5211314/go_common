package docr

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

func TestNewTTEmptyAppKey(t *testing.T) {
	_, err := NewTT(TTConfig{})
	if err == nil {
		t.Fatal("期望 AppKey 为空时报错")
	}
}

func TestClampPollInterval(t *testing.T) {
	if got := clampPollInterval(0); got != 2*time.Second {
		t.Fatalf("空间隔默认 2s，得到 %v", got)
	}
	if got := clampPollInterval(200 * time.Millisecond); got != time.Second {
		t.Fatalf("低于 1s 应抬到 1s，得到 %v", got)
	}
	if got := clampPollInterval(3 * time.Second); got != 3*time.Second {
		t.Fatalf("合法间隔应保持，得到 %v", got)
	}
}

func TestMapTTStatus(t *testing.T) {
	ok := mapTT(ttEnvelope{Status: json.RawMessage("1"), Msg: "ok"}, 7)
	if !ok.IsOK() || ok.Data != 7 {
		t.Fatalf("status=1 应为成功: %+v", ok)
	}
	fail := mapTT(ttEnvelope{Status: json.RawMessage("2"), Msg: "余额不足"}, 0)
	if fail.IsOK() || fail.Code != 2 || fail.Msg != "余额不足" {
		t.Fatalf("status!=1 应 Fail: %+v", fail)
	}
	if fail.Code == dresult.CodeOK {
		t.Fatal("失败码不得为 200")
	}
}

func TestPointsAndRecognize(t *testing.T) {
	var resultsN atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/points"):
			if r.URL.Query().Get("appkey") != "k" {
				t.Errorf("points 未带 appkey")
			}
			_, _ = w.Write([]byte(`{"status":1,"points":42,"msg":"ok"}`))
		case strings.HasSuffix(r.URL.Path, "/recognize"):
			body, _ := io.ReadAll(r.Body)
			s := string(body)
			if !strings.Contains(s, "gt=abc") {
				t.Errorf("recognize 缺少 gt: %s", body)
			}
			if !strings.Contains(s, "devkey="+ttFixedDevKey) {
				t.Errorf("recognize 缺少固定 DevKey: %s", body)
			}
			if !strings.Contains(s, "referer=") {
				t.Errorf("recognize 缺少 referer: %s", body)
			}
			if !strings.Contains(s, "mmt_key=") {
				t.Errorf("recognize 缺少 mmt_key: %s", body)
			}
			if !strings.Contains(s, "ts_risktype=slide") {
				t.Errorf("recognize 缺少 ts_risktype: %s", body)
			}
			_, _ = w.Write([]byte(`{"status":1,"resultid":"rid-1"}`))
		case strings.HasSuffix(r.URL.Path, "/results"):
			n := resultsN.Add(1)
			if n == 1 {
				_, _ = w.Write([]byte(`{"status":0,"msg":"识别中"}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":1,"time":12,"data":{"seccode":"x"}}`))
		case strings.HasSuffix(r.URL.Path, "/recognize2"):
			_, _ = w.Write([]byte(`{"status":1,"time":8,"data":"validate-token"}`))
		case strings.HasSuffix(r.URL.Path, "/recognize3"):
			body, _ := io.ReadAll(r.Body)
			s := string(body)
			if strings.Contains(s, "itemid=300") {
				_, _ = w.Write([]byte(`{"status":1,"time":9,"data":{"type":1001,"ticket":"t","randstr":"r","sid":"s"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":1,"time":10,"data":{"cookie":"x5sec=1;","token":"tok"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cli, err := NewTT(TTConfig{AppKey: "k", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}

	pr := cli.Points()
	if !pr.IsOK() || pr.Data.Points != 42 {
		t.Fatalf("Points: %+v", pr)
	}

	gr := cli.Geetest(TTGeetestOpts{
		GT: "abc", ItemID: "1", Referer: "https://a",
		MMTKey: `{"mmt_key":"x"}`, TSRiskType: "slide",
		PollInterval: time.Second, MaxWait: 5 * time.Second,
	})
	if !gr.IsOK() || gr.Data.ResultID != "rid-1" || !strings.Contains(string(gr.Data.Data), "seccode") {
		t.Fatalf("Geetest: %+v", gr)
	}

	yr := cli.Yidun(TTYidunOpts{ID: "yd", Referer: "https://a"})
	if !yr.IsOK() || !strings.Contains(string(yr.Data.Data), "validate-token") {
		t.Fatalf("Yidun: %+v", yr)
	}

	tr := cli.Tencent(TTTencentOpts{ID: "192962660", Referer: "https://a"})
	if !tr.IsOK() || tr.Data.Ticket != "t" || tr.Data.Type != "1001" {
		t.Fatalf("Tencent: %+v", tr)
	}

	xr := cli.X82y(TTX82yOpts{Referer: "https://a"})
	if !xr.IsOK() || xr.Data.Cookie != "x5sec=1;" {
		t.Fatalf("X82y: %+v", xr)
	}
}

func TestEmptyOpts(t *testing.T) {
	cli, err := NewTT(TTConfig{AppKey: "k", BaseURL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	if r := cli.Geetest(TTGeetestOpts{}); r.IsOK() || r.Msg != "GT 为空" {
		t.Fatalf("Geetest 空参: %+v", r)
	}
	if r := cli.Geetest(TTGeetestOpts{GT: "g", ItemID: "1"}); r.IsOK() || r.Msg != "Referer 为空" {
		t.Fatalf("Geetest 空 Referer: %+v", r)
	}
	if r := cli.Yidun(TTYidunOpts{ID: "x"}); r.IsOK() || r.Msg != "Referer 为空" {
		t.Fatalf("Yidun 空 Referer: %+v", r)
	}
	if r := cli.Tencent(TTTencentOpts{}); r.IsOK() || r.Msg != "ID 为空" {
		t.Fatalf("Tencent 空 ID: %+v", r)
	}
	if r := cli.X82y(TTX82yOpts{}); r.IsOK() || !strings.Contains(r.Msg, "至少填一项") {
		t.Fatalf("X82y 空参: %+v", r)
	}
}
