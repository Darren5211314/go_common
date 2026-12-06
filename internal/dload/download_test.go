package dload

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// serveRange 返回支持 Range 的测试内容。
func serveRange(content []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", "application/octet-stream")
		rangeHeader := r.Header.Get("Range")
		if r.Method == http.MethodHead || rangeHeader == "" {
			w.Header().Set("Content-Length", strconv.Itoa(len(content)))
			if r.Method != http.MethodHead {
				_, _ = w.Write(content)
			}
			return
		}
		var start, end int
		if _, err := fmt.Sscanf(rangeHeader, "bytes=%d-%d", &start, &end); err != nil {
			if _, err = fmt.Sscanf(rangeHeader, "bytes=%d-", &start); err != nil {
				http.Error(w, "bad range", http.StatusBadRequest)
				return
			}
			end = len(content) - 1
		}
		if end >= len(content) {
			end = len(content) - 1
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(content)))
		w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(content[start : end+1])
	}
}

// testContent 生成可校验的确定性内容。
func testContent(size int) []byte {
	content := make([]byte, size)
	for i := range content {
		content[i] = byte(i * 31 % 251)
	}
	return content
}

// TestDownloadChunks 验证分片并发下载内容完整。
func TestDownloadChunks(t *testing.T) {
	content := testContent(300 * 1024)
	server := httptest.NewServer(serveRange(content))
	defer server.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "file.bin")
	result, err := Download(server.URL+"/file.bin", target, Options{Concurrency: 4, TimeoutSec: 10})
	if err != nil {
		t.Fatal(err)
	}
	if result.Size != int64(len(content)) {
		t.Fatalf("size=%d, want %d", result.Size, len(content))
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatal("下载内容不一致")
	}
}

// TestDownloadResume 验证从 .part 断点续传。
func TestDownloadResume(t *testing.T) {
	content := testContent(200 * 1024)
	server := httptest.NewServer(serveRange(content))
	defer server.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "resume.bin")
	half := len(content) / 2
	if err := os.WriteFile(target+".part", content[:half], 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Download(server.URL+"/resume.bin", target, Options{Resume: true, TimeoutSec: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Resumed {
		t.Fatal("应标记为续传")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("续传内容不一致: got=%d want=%d", len(got), len(content))
	}
}

// TestDownloadRejectsIncompleteTruncatedPart 验证 Truncate 满尺寸但未完成的 .part 不会被当成成功。
func TestDownloadRejectsIncompleteTruncatedPart(t *testing.T) {
	content := testContent(64 * 1024)
	server := httptest.NewServer(serveRange(content))
	defer server.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "hole.bin")
	part := target + ".part"
	f, err := os.Create(part)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(int64(len(content))); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := writePartMeta(part, int64(len(content)), false); err != nil {
		t.Fatal(err)
	}

	result, err := Download(server.URL+"/hole.bin", target, Options{Resume: true, Concurrency: 2, TimeoutSec: 10})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("应重下完整内容: got=%d want=%d", len(got), len(content))
	}
	if _, err := os.Stat(part + ".meta"); !os.IsNotExist(err) {
		t.Fatalf("成功后应删除 meta: %v", err)
	}
}

// TestDownloadDirectory 验证传入目录时自动取 URL 文件名。
func TestDownloadDirectory(t *testing.T) {
	content := []byte("hello download")
	server := httptest.NewServer(serveRange(content))
	defer server.Close()

	dir := t.TempDir()
	result, err := Download(server.URL+"/demo.txt", dir+string(os.PathSeparator), Options{TimeoutSec: 10})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(result.Path, "demo.txt") {
		t.Fatalf("path=%q", result.Path)
	}
	got, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("内容=%q", got)
	}
}
