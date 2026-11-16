package dfile

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const defaultTextSep = "----"

// 按目标路径分片加锁：同一进程内同文件串行写，不同文件尽量互不阻塞。
// 用固定数量的锁而不是 map，避免长期运行写入大量不同文件时锁表无限增长。
const textLockStripes = 32

var textLocks [textLockStripes]sync.Mutex

// textLock 返回某路径对应的锁；Windows 路径大小写不敏感，统一转小写再取模。
func textLock(path string) *sync.Mutex {
	key := filepath.Clean(path)
	if abs, err := filepath.Abs(key); err == nil {
		key = abs
	}
	key = strings.ToLower(key)
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &textLocks[h.Sum32()%textLockStripes]
}

// SaveText 将若干内容用分隔符拼接后写入文件（UTF-8）。
// 分隔符为空时使用默认 "----"；自动创建父目录。
// sep 仅用于同一次 content 的字段拼接。
// overwrite=false 追加：写入一条完整记录，记录之间保证恰好一个换行，行末有 \n。
// overwrite=true 覆盖写入 body（不自动补换行），先写临时文件再原子替换。
// 同一进程内对同一文件的并发写入是安全的；跨进程同时写同一文件仍需调用方另行加锁。
func saveText(path, sep string, overwrite bool, content ...string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return ErrEmptyPath
	}
	if sep == "" {
		sep = defaultTextSep
	}
	body := strings.Join(content, sep)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	mu := textLock(path)
	mu.Lock()
	defer mu.Unlock()

	if overwrite {
		return writeFileAtomic(path, []byte(body))
	}
	return appendRecord(path, body)
}

// appendRecord 追加一条记录：把「必要的前置换行 + 正文 + 结尾换行」拼成一次写入，
// 避免多次 Write 在并发或异常中断时留下半行，也避免原文件已换行时多出空行。
func appendRecord(path, body string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	if body == "" {
		return nil
	}

	info, err := f.Stat()
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if info.Size() > 0 {
		last, err := lastByte(path, info.Size())
		if err != nil {
			return err
		}
		if last != '\n' {
			buf.WriteByte('\n')
		}
	}
	buf.WriteString(body)
	if !strings.HasSuffix(body, "\n") {
		buf.WriteByte('\n')
	}
	_, err = f.Write(buf.Bytes())
	return err
}

// lastByte 读取文件最后一个字节，用于判断是否已以换行结尾。
func lastByte(path string, size int64) (byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	b := make([]byte, 1)
	if _, err := f.ReadAt(b, size-1); err != nil {
		return 0, err
	}
	return b[0], nil
}

// writeFileAtomic 先写同目录临时文件再替换目标文件，避免中断时留下半截内容。
func writeFileAtomic(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	var renameErr error
	for i := 0; i < 8; i++ {
		if renameErr = os.Rename(tmp, path); renameErr == nil {
			return nil
		}
		// Windows 上目标可能被杀毒软件或编辑器短暂占用，短间隔重试即可恢复
		time.Sleep(time.Duration(10*(i+1)) * time.Millisecond)
	}
	// 重命名始终失败时退化为原地覆盖，至少保证内容能落盘
	if err := os.WriteFile(path, data, 0o644); err == nil {
		_ = os.Remove(tmp)
		return nil
	}
	_ = os.Remove(tmp)
	return renameErr
}
