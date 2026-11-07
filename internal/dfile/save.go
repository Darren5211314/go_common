package dfile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const defaultTextSep = "----"

// SaveText 将若干内容用分隔符拼接后写入文件（UTF-8）。
// 分隔符为空时使用默认 "----"；自动创建父目录。
// sep 仅用于同一次 content 的字段拼接。
// overwrite=false 追加：文件已有内容时先换行再写 body，且保证行末有 \n（一行一条）。
// overwrite=true 覆盖写入 body（不自动补换行）。
// 同文件并发写无内置锁，需调用方自行同步。
func saveText(path, sep string, overwrite bool, content ...string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("路径为空")
	}
	if sep == "" {
		sep = defaultTextSep
	}
	body := strings.Join(content, sep)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if overwrite {
		return os.WriteFile(path, []byte(body), 0o644)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() > 0 && body != "" {
		if _, err = f.WriteString("\n"); err != nil {
			return err
		}
	}
	if _, err = f.WriteString(body); err != nil {
		return err
	}
	if body != "" && !strings.HasSuffix(body, "\n") {
		_, err = f.WriteString("\n")
	}
	return err
}
