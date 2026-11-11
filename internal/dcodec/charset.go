package dcodec

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"
)

// bomCharset 根据 BOM 判断字符集；无 BOM 返回空串。
func bomCharset(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return "utf-8"
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return "utf-16le"
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return "utf-16be"
	}
	return ""
}

// charsetFromContentType 从 Content-Type 中提取 charset 参数。
func charsetFromContentType(contentType string) string {
	lower := strings.ToLower(contentType)
	index := strings.Index(lower, "charset=")
	if index < 0 {
		return ""
	}
	value := contentType[index+len("charset="):]
	if end := strings.IndexAny(value, ";,"); end >= 0 {
		value = value[:end]
	}
	return strings.Trim(strings.TrimSpace(value), `"'`)
}

// charsetFromMeta 扫描 HTML 头部 meta 声明中的 charset。
func charsetFromMeta(data []byte) string {
	limit := len(data)
	if limit > 4096 {
		limit = 4096
	}
	lower := bytes.ToLower(data[:limit])
	index := bytes.Index(lower, []byte("charset="))
	if index < 0 {
		return ""
	}
	value := lower[index+len("charset="):]
	end := len(value)
	for i, ch := range value {
		if ch == '>' || ch == '/' || ch == ' ' || ch == ';' || ch == '=' {
			end = i
			break
		}
	}
	return strings.Trim(strings.TrimSpace(string(value[:end])), `"'`)
}

// normalizeCharset 归一化字符集名（GBK/GB2312 统一按 GB18030 处理，后者是其超集）。
func normalizeCharset(charset string) string {
	name := strings.ToLower(strings.TrimSpace(charset))
	name = strings.Trim(name, `"'`)
	switch name {
	case "", "utf8":
		return "utf-8"
	case "gb2312", "gbk", "x-gbk", "cp936":
		return "gb18030"
	}
	return name
}

// DetectCharset 推断字节串字符集，返回规范名（如 "utf-8"、"gb18030"、"big5"）。
// 顺序：BOM → Content-Type → HTML meta → UTF-8 校验 → gb18030 兜底。
func DetectCharset(contentType string, data []byte) string {
	if charset := bomCharset(data); charset != "" {
		return charset
	}
	if charset := charsetFromContentType(contentType); charset != "" {
		return normalizeCharset(charset)
	}
	if charset := charsetFromMeta(data); charset != "" {
		return normalizeCharset(charset)
	}
	if utf8.Valid(data) {
		return "utf-8"
	}
	return "gb18030"
}

// ToUTF8 把指定字符集的字节串转为 UTF-8 文本；字符集为空或已是 UTF-8 时直接返回。
func ToUTF8(data []byte, charset string) (string, error) {
	name := normalizeCharset(charset)
	if name == "utf-8" {
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})), nil
	}
	enc, err := htmlindex.Get(name)
	if err != nil {
		return "", err
	}
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Convert 把 data 从 fromCharset 转为 toCharset，返回转换后的字节。
func Convert(data []byte, fromCharset, toCharset string) ([]byte, error) {
	from := normalizeCharset(fromCharset)
	to := normalizeCharset(toCharset)
	if from == to {
		return data, nil
	}
	text, err := ToUTF8(data, from)
	if err != nil {
		return nil, err
	}
	if to == "utf-8" {
		return []byte(text), nil
	}
	enc, err := htmlindex.Get(to)
	if err != nil {
		return nil, err
	}
	return enc.NewEncoder().Bytes([]byte(text))
}

// AutoToUTF8 先探测字符集再转为 UTF-8，同时返回探测结果。
func AutoToUTF8(contentType string, data []byte) (string, string, error) {
	charset := DetectCharset(contentType, data)
	text, err := ToUTF8(data, charset)
	return text, charset, err
}
