package dcrypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"

	"github.com/emmansun/gmsm/sm3"
)

// MD5 计算 MD5 摘要，返回小写十六进制。
// 警告：MD5 已不适合安全场景，仅用于校验或兼容旧协议。
func MD5(data string) string {
	sum := md5.Sum([]byte(data))
	return encodeHex(sum[:])
}

// SHA1 计算 SHA1 摘要，返回小写十六进制。
// 警告：SHA1 已不适合安全场景，仅用于校验或兼容旧协议。
func SHA1(data string) string {
	sum := sha1.Sum([]byte(data))
	return encodeHex(sum[:])
}

// SHA256 计算 SHA256 摘要，返回小写十六进制。
func SHA256(data string) string {
	sum := sha256.Sum256([]byte(data))
	return encodeHex(sum[:])
}

// SHA512 计算 SHA512 摘要，返回小写十六进制。
func SHA512(data string) string {
	sum := sha512.Sum512([]byte(data))
	return encodeHex(sum[:])
}

// SM3 计算国密 SM3 摘要，返回小写十六进制。
func SM3(data string) string {
	sum := sm3.Sum([]byte(data))
	return encodeHex(sum[:])
}
