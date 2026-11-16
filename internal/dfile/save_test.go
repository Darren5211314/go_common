package dfile

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// 并发追加同一文件时不能出现半行或多余空行。
func TestSaveTextConcurrentAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	const n = 200

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := saveText(path, "----", false, "账号", "密码"); err != nil {
				t.Errorf("saveText 出错：%v", err)
			}
		}()
	}
	wg.Wait()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != n {
		t.Fatalf("期望 %d 行，实际 %d 行", n, len(lines))
	}
	for i, line := range lines {
		if line != "账号----密码" {
			t.Fatalf("第 %d 行内容异常：%q", i+1, line)
		}
	}
}

// 追加时不在已换行结尾的文件后制造空行，未换行结尾时补一个换行。
func TestSaveTextAppendNewline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")

	if err := saveText(path, "----", false, "第一行"); err != nil {
		t.Fatal(err)
	}
	if err := saveText(path, "----", false, "第二行"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "第一行\n第二行\n"; got != want {
		t.Fatalf("追加结果不正确，期望 %q，实际 %q", want, got)
	}
}

// 覆盖写保留原内容语义，并支持重复覆盖。
func TestSaveTextOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.txt")

	if err := saveText(path, "----", true, "旧", "内容"); err != nil {
		t.Fatal(err)
	}
	if err := saveText(path, "----", true, "新内容"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "新内容"; got != want {
		t.Fatalf("覆盖结果不正确，期望 %q，实际 %q", want, got)
	}
}
