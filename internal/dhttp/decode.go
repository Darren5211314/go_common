package dhttp

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"io"
	"strings"

	"github.com/andybalholm/brotli"

	"gitee.com/darren8/go-private-modules/internal/dcodec"
)

// decodeBody 按 Content-Encoding 解压响应体，并把文本类响应转为 UTF-8。
// 返回处理后的字节与探测到的字符集（二进制响应为空）。
func decodeBody(contentType, contentEncoding string, payload []byte) ([]byte, string) {
	payload = decompress(contentEncoding, payload)
	if len(payload) == 0 {
		return payload, ""
	}
	if !isTextContent(contentType) {
		return payload, ""
	}
	charset := dcodec.DetectCharset(contentType, payload)
	if charset == "utf-8" {
		return payload, charset
	}
	text, err := dcodec.ToUTF8(payload, charset)
	if err != nil {
		return payload, charset
	}
	return []byte(text), charset
}

// decompress 支持 br / gzip / deflate；未知编码或解压失败时原样返回。
func decompress(contentEncoding string, payload []byte) []byte {
	var reader io.Reader
	switch strings.ToLower(strings.TrimSpace(contentEncoding)) {
	case "br":
		reader = brotli.NewReader(bytes.NewReader(payload))
	case "gzip", "x-gzip":
		gzipReader, err := gzip.NewReader(bytes.NewReader(payload))
		if err != nil {
			return payload
		}
		defer gzipReader.Close()
		reader = gzipReader
	case "deflate":
		zlibReader, err := zlib.NewReader(bytes.NewReader(payload))
		if err != nil {
			return payload
		}
		defer zlibReader.Close()
		reader = zlibReader
	default:
		return payload
	}
	out, err := io.ReadAll(io.LimitReader(reader, 32<<20))
	if err != nil {
		return payload
	}
	return out
}

// isTextContent 判断是否文本类响应（仅文本类才做字符集转换）。
func isTextContent(contentType string) bool {
	lower := strings.ToLower(contentType)
	if lower == "" {
		return true // 未声明时按文本尝试
	}
	for _, prefix := range []string{
		"text/", "application/json", "application/javascript", "application/xml",
		"application/xhtml", "application/rss", "application/atom", "image/svg",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}
