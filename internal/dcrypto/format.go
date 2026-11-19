package dcrypto

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// Fmt 表示密钥、IV、密文的编解码格式。
type Fmt string

const (
	// Hex 十六进制（小写输出）。
	Hex Fmt = "hex"
	// Base64 标准 Base64。
	Base64 Fmt = "base64"
	// UTF8 按原文字节解释（密钥/IV 常用）。
	UTF8 Fmt = "utf8"
	// Upper 大写十六进制（主要用于摘要输出）。
	Upper Fmt = "upper"
)

// Padding 对称分组填充方式（CBC/ECB）。
type Padding string

const (
	// PKCS7 PKCS#7 / PKCS#5 填充（默认）。
	PKCS7 Padding = "pkcs7"
	// Zero 零字节填充。
	Zero Padding = "zero"
	// None 不填充（明文长度须已对齐块大小）。
	None Padding = "none"
)

// ErrFmt 表示不支持的编码格式。
var ErrFmt = errors.New("编码格式无效")

func normalizeFmt(f Fmt, def Fmt) Fmt {
	f = Fmt(strings.ToLower(strings.TrimSpace(string(f))))
	if f == "" {
		return def
	}
	switch f {
	case Hex, Base64, UTF8, Upper:
		return f
	default:
		return def
	}
}

func normalizePadding(p Padding) Padding {
	p = Padding(strings.ToLower(strings.TrimSpace(string(p))))
	if p == "" {
		return PKCS7
	}
	switch p {
	case PKCS7, Zero, None:
		return p
	default:
		return PKCS7
	}
}

func decodeByFmt(text string, f Fmt) ([]byte, error) {
	f = normalizeFmt(f, Hex)
	text = strings.TrimSpace(text)
	switch f {
	case UTF8:
		return []byte(text), nil
	case Hex, Upper:
		text = strings.ReplaceAll(text, " ", "")
		return hex.DecodeString(text)
	case Base64:
		return base64.StdEncoding.DecodeString(text)
	default:
		return nil, ErrFmt
	}
}

func encodeByFmt(data []byte, f Fmt) string {
	f = normalizeFmt(f, Hex)
	switch f {
	case UTF8:
		return string(data)
	case Hex:
		return hex.EncodeToString(data)
	case Upper:
		return strings.ToUpper(hex.EncodeToString(data))
	case Base64:
		return base64.StdEncoding.EncodeToString(data)
	default:
		return hex.EncodeToString(data)
	}
}
