package dhttp

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andybalholm/brotli"

	"gitee.com/darren8/go-private-modules/internal/dcodec"
)

// TestEncodeData 覆盖表单、JSON 与 multipart 三种请求体。
func TestEncodeData(t *testing.T) {
	body, contentType, err := encodeData(map[string]string{"a": "1", "b": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "application/x-www-form-urlencoded" || !strings.Contains(string(body), "a=1") {
		t.Fatalf("form 编码异常: %s %s", contentType, body)
	}

	body, contentType, err = encodeData(map[string]any{"name": "张三", "age": 18})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(contentType, "application/json") || !strings.Contains(string(body), `"张三"`) {
		t.Fatalf("JSON 编码异常: %s %s", contentType, body)
	}

	dir := t.TempDir()
	filePath := filepath.Join(dir, "upload.txt")
	if err = os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	form := NewForm().Set("field", "value").AddFile("file", filePath)
	body, contentType, err = encodeData(form)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		t.Fatalf("multipart Content-Type 异常: %s", contentType)
	}
	if !bytes.Contains(body, []byte("hello")) || !bytes.Contains(body, []byte(`name="file"`)) {
		t.Fatalf("multipart 内容异常: %s", body)
	}
}

// TestDecodeBody 验证 br/gzip 解压与字符集自动转 UTF-8。
func TestDecodeBody(t *testing.T) {
	gbkData, err := dcodec.Convert([]byte("中文"), "utf-8", "gbk")
	if err != nil {
		t.Fatal(err)
	}

	compressed := &bytes.Buffer{}
	brotliWriter := brotli.NewWriter(compressed)
	if _, err = brotliWriter.Write(gbkData); err != nil {
		t.Fatal(err)
	}
	_ = brotliWriter.Close()

	payload, charset := decodeBody("text/html", "br", compressed.Bytes())
	if string(payload) != "中文" || charset != "gb18030" {
		t.Fatalf("br 解码异常: payload=%q charset=%q", payload, charset)
	}

	gzipBuf := &bytes.Buffer{}
	gzipWriter := gzip.NewWriter(gzipBuf)
	if _, err = gzipWriter.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	_ = gzipWriter.Close()
	payload, _ = decodeBody("text/plain", "gzip", gzipBuf.Bytes())
	if string(payload) != "hello" {
		t.Fatalf("gzip 解码异常: %q", payload)
	}

	// 二进制内容不做字符集转换。
	payload, charset = decodeBody("image/png", "", gbkData)
	if !bytes.Equal(payload, gbkData) || charset != "" {
		t.Fatalf("二进制被误转: %q %q", charset, payload)
	}
}

// TestSendCharsetAndGzip 通过本地服务验证响应自动转 UTF-8。
func TestSendCharsetAndGzip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gbkData, _ := dcodec.Convert([]byte("你好爬虫"), "utf-8", "gbk")
		w.Header().Set("Content-Type", "text/html; charset=gbk")
		_, _ = w.Write(gbkData)
	}))
	defer server.Close()

	resp, err := newClient().Send("GET", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetBody() != "你好爬虫" {
		t.Fatalf("body=%q charset=%q", resp.GetBody(), resp.GetCharset())
	}
	if resp.GetCharset() != "gb18030" {
		t.Fatalf("charset=%q", resp.GetCharset())
	}
}

// TestFingerprintProfiles 验证内置指纹名可枚举。
func TestFingerprintProfiles(t *testing.T) {
	names := TLSProfileNames()
	if len(names) == 0 {
		t.Fatal("内置指纹为空")
	}
	if defaultProfileName() == "" {
		t.Fatal("默认指纹为空")
	}
	if _, err := normalizeTLSProfile(123); err == nil {
		t.Fatal("非法指纹类型应报错")
	}
	if _, err := normalizeTLSProfile("chrome_133"); err != nil {
		t.Fatal(err)
	}

	// 构建指纹客户端与自定义 ClientHello（不发请求，仅验证参数装配）。
	client, err := newFingerprintClient(&TLSProfile{Name: defaultProfileName()}, time.Second, "", newSimpleJar(""), false)
	if err != nil {
		t.Fatal(err)
	}
	if client == nil {
		t.Fatal("指纹客户端为空")
	}
	if _, err = buildCustomProfile(&TLSSpec{
		Base:          defaultProfileName(),
		MinVersion:    TLS12,
		MaxVersion:    TLS13,
		ALPN:          []string{"http/1.1"},
		DisableGREASE: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = buildCustomProfile(&TLSSpec{Base: "not_exists_profile"}); err == nil {
		t.Fatal("未知 Base 应报错")
	}
}
