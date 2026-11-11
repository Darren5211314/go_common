package dcodec

import "testing"

// TestDetectCharset 覆盖 BOM、Content-Type、meta 与 UTF-8 兜底。
func TestDetectCharset(t *testing.T) {
	gbkData, err := toGBK("中文测试")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		contentType string
		data        []byte
		want        string
	}{
		{"BOM", "", []byte{0xEF, 0xBB, 0xBF, 'a'}, "utf-8"},
		{"ContentType", "text/html; charset=gbk", gbkData, "gb18030"},
		{"Meta", "", []byte(`<meta charset="gb2312">` + "中文"), "gb18030"},
		{"UTF8", "", []byte("中文"), "utf-8"},
		{"Fallback", "", gbkData, "gb18030"},
	}
	for _, oneCase := range cases {
		if got := DetectCharset(oneCase.contentType, oneCase.data); got != oneCase.want {
			t.Fatalf("%s: got %q, want %q", oneCase.name, got, oneCase.want)
		}
	}
}

// TestAutoToUTF8 验证 GBK 自动转 UTF-8。
func TestAutoToUTF8(t *testing.T) {
	gbkData, err := toGBK("逆向抓取")
	if err != nil {
		t.Fatal(err)
	}
	text, charset, err := AutoToUTF8("text/html; charset=gbk", gbkData)
	if err != nil {
		t.Fatal(err)
	}
	if text != "逆向抓取" {
		t.Fatalf("text=%q", text)
	}
	if charset != "gb18030" {
		t.Fatalf("charset=%q", charset)
	}
}

// TestConvert 验证 GBK 与 UTF-8 互转。
func TestConvert(t *testing.T) {
	gbkData, err := Convert([]byte("你好"), "utf-8", "gbk")
	if err != nil {
		t.Fatal(err)
	}
	back, err := Convert(gbkData, "gbk", "utf-8")
	if err != nil {
		t.Fatal(err)
	}
	if string(back) != "你好" {
		t.Fatalf("back=%q", back)
	}
}
