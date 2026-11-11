package dlog

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// rotateWriter 按大小轮转的日志写入器：写满后重命名旧文件并按需保留/压缩。
type rotateWriter struct {
	mu         sync.Mutex
	path       string
	maxBytes   int64
	maxBackups int
	compress   bool

	file *os.File
	size int64
}

func newRotateWriter(path string, maxSizeMB, maxBackups int, compress bool) (*rotateWriter, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("日志文件路径为空")
	}
	if maxSizeMB <= 0 {
		maxSizeMB = 100
	}
	if maxBackups == 0 {
		maxBackups = 5
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	writer := &rotateWriter{
		path:       path,
		maxBytes:   int64(maxSizeMB) << 20,
		maxBackups: maxBackups,
		compress:   compress,
	}
	if info, err := os.Stat(path); err == nil {
		writer.size = info.Size()
	}
	return writer, nil
}

// Write 写入日志并按需轮转，满足 io.Writer 接口；并发安全。
func (w *rotateWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		if err := w.open(); err != nil {
			return 0, err
		}
	}
	if w.size > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

// Sync 刷新到磁盘；zap 关闭时也会调用。
func (w *rotateWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Sync()
}

// Close 关闭当前文件。
func (w *rotateWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func (w *rotateWriter) open() error {
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w.file = file
	if info, statErr := file.Stat(); statErr == nil {
		w.size = info.Size()
	}
	return nil
}

func (w *rotateWriter) rotate() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	backup := fmt.Sprintf("%s.%s", w.path, time.Now().Format("20060102-150405.000"))
	if err := os.Rename(w.path, backup); err != nil && !os.IsNotExist(err) {
		return err
	}
	if w.compress {
		if err := compressFile(backup); err != nil {
			// 压缩失败不影响继续写日志
			_ = err
		}
	}
	w.prune()
	return w.open()
}

// prune 保留最近 maxBackups 个历史文件，其余删除；maxBackups<0 表示不清理。
func (w *rotateWriter) prune() {
	if w.maxBackups < 0 {
		return
	}
	matches, err := filepath.Glob(w.path + ".*")
	if err != nil || len(matches) <= w.maxBackups {
		return
	}
	type backupFile struct {
		name    string
		modTime time.Time
	}
	backups := make([]backupFile, 0, len(matches))
	for _, name := range matches {
		info, statErr := os.Stat(name)
		if statErr != nil || info.IsDir() {
			continue
		}
		backups = append(backups, backupFile{name: name, modTime: info.ModTime()})
	}
	if len(backups) <= w.maxBackups {
		return
	}
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].modTime.After(backups[j].modTime)
	})
	for _, item := range backups[w.maxBackups:] {
		_ = os.Remove(item.name)
	}
}

func compressFile(path string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(path+".gz", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer dst.Close()

	gzipWriter := gzip.NewWriter(dst)
	if _, err = io.Copy(gzipWriter, src); err != nil {
		_ = gzipWriter.Close()
		return err
	}
	if err = gzipWriter.Close(); err != nil {
		return err
	}
	return os.Remove(path)
}
