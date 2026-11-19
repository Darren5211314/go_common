package dcrypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"

	"github.com/emmansun/gmsm/sm3"
)

// MD5 计算 MD5，返回小写十六进制。
func MD5(data string) string { return encodeByFmt(md5Sum(data), Hex) }

// MD5Upper 计算 MD5，返回大写十六进制。
func MD5Upper(data string) string { return encodeByFmt(md5Sum(data), Upper) }

// MD5Base64 计算 MD5，返回 Base64。
func MD5Base64(data string) string { return encodeByFmt(md5Sum(data), Base64) }

// SHA1 计算 SHA1，返回小写十六进制。
func SHA1(data string) string { return encodeByFmt(sha1Sum(data), Hex) }

// SHA1Upper 计算 SHA1，返回大写十六进制。
func SHA1Upper(data string) string { return encodeByFmt(sha1Sum(data), Upper) }

// SHA1Base64 计算 SHA1，返回 Base64。
func SHA1Base64(data string) string { return encodeByFmt(sha1Sum(data), Base64) }

// SHA256 计算 SHA256，返回小写十六进制。
func SHA256(data string) string { return encodeByFmt(sha256Sum(data), Hex) }

// SHA256Upper 计算 SHA256，返回大写十六进制。
func SHA256Upper(data string) string { return encodeByFmt(sha256Sum(data), Upper) }

// SHA256Base64 计算 SHA256，返回 Base64。
func SHA256Base64(data string) string { return encodeByFmt(sha256Sum(data), Base64) }

// SHA512 计算 SHA512，返回小写十六进制。
func SHA512(data string) string { return encodeByFmt(sha512Sum(data), Hex) }

// SHA512Upper 计算 SHA512，返回大写十六进制。
func SHA512Upper(data string) string { return encodeByFmt(sha512Sum(data), Upper) }

// SHA512Base64 计算 SHA512，返回 Base64。
func SHA512Base64(data string) string { return encodeByFmt(sha512Sum(data), Base64) }

// SM3 计算国密 SM3，返回小写十六进制。
func SM3(data string) string { return encodeByFmt(sm3Sum(data), Hex) }

// SM3Upper 计算国密 SM3，返回大写十六进制。
func SM3Upper(data string) string { return encodeByFmt(sm3Sum(data), Upper) }

// SM3Base64 计算国密 SM3，返回 Base64。
func SM3Base64(data string) string { return encodeByFmt(sm3Sum(data), Base64) }

func md5Sum(data string) []byte {
	sum := md5.Sum([]byte(data))
	return sum[:]
}

func sha1Sum(data string) []byte {
	sum := sha1.Sum([]byte(data))
	return sum[:]
}

func sha256Sum(data string) []byte {
	sum := sha256.Sum256([]byte(data))
	return sum[:]
}

func sha512Sum(data string) []byte {
	sum := sha512.Sum512([]byte(data))
	return sum[:]
}

func sm3Sum(data string) []byte {
	sum := sm3.Sum([]byte(data))
	return sum[:]
}
