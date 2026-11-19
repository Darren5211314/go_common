package dcrypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"

	"github.com/emmansun/gmsm/sm3"
)

// MD5 计算 MD5 摘要。outFmt 传空则默认小写 Hex；也可用 Upper / Base64。
func MD5(data string, outFmt Fmt) string {
	return encodeByFmt(md5Sum(data), normalizeFmt(outFmt, Hex))
}

// SHA1 计算 SHA1 摘要。outFmt 传空则默认小写 Hex。
func SHA1(data string, outFmt Fmt) string {
	return encodeByFmt(sha1Sum(data), normalizeFmt(outFmt, Hex))
}

// SHA256 计算 SHA256 摘要。outFmt 传空则默认小写 Hex。
func SHA256(data string, outFmt Fmt) string {
	return encodeByFmt(sha256Sum(data), normalizeFmt(outFmt, Hex))
}

// SHA512 计算 SHA512 摘要。outFmt 传空则默认小写 Hex。
func SHA512(data string, outFmt Fmt) string {
	return encodeByFmt(sha512Sum(data), normalizeFmt(outFmt, Hex))
}

// SM3 计算国密 SM3 摘要。outFmt 传空则默认小写 Hex。
func SM3(data string, outFmt Fmt) string {
	return encodeByFmt(sm3Sum(data), normalizeFmt(outFmt, Hex))
}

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
