package dlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotateWriter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")

	writer, err := newRotateWriter(path, 1, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, 700*1024)
	if _, err = writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if _, err = writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}

	backups, err := filepath.Glob(path + ".*")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("期望 1 个轮转文件，实际=%v", backups)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != int64(len(payload)) {
		t.Fatalf("当前文件大小=%d", info.Size())
	}
}

func TestConfigureWritesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")

	cfg := defaultConfig()
	cfg.Console = false
	cfg.File = path
	cfg.Level = "info"
	if err := Configure(cfg); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		restore := defaultConfig()
		_ = Configure(restore)
	})

	Info("hello-file", "k", "v")
	if err := Sync(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "hello-file") {
		t.Fatalf("文件内容缺少日志: %s", string(data))
	}

	// info 级别下 debug 不应落盘
	Debug("should-be-filtered")
	_ = Sync()
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "should-be-filtered") {
		t.Fatal("debug 日志不应写入 info 级别的文件")
	}
}

func TestSetLevelInvalid(t *testing.T) {
	if err := SetLevel("not-a-level"); err == nil {
		t.Fatal("非法级别应返回错误")
	}
}
