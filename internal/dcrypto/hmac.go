package dcrypto

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"hash"
)

// HMACSHA1 UTF-8 密钥，返回小写 hex。
func HMACSHA1(data, key string) (string, error) {
	return HMACSHA1Full(data, key, UTF8, Hex)
}

// HMACSHA256 UTF-8 密钥，返回小写 hex。
func HMACSHA256(data, key string) (string, error) {
	return HMACSHA256Full(data, key, UTF8, Hex)
}

// HMACSHA512 UTF-8 密钥，返回小写 hex。
func HMACSHA512(data, key string) (string, error) {
	return HMACSHA512Full(data, key, UTF8, Hex)
}

// HMACSHA1Full 可指定密钥编码与输出格式。
func HMACSHA1Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return hmacOut(data, key, keyFmt, outFmt, sha1.New)
}

// HMACSHA256Full 可指定密钥编码与输出格式。
func HMACSHA256Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return hmacOut(data, key, keyFmt, outFmt, sha256.New)
}

// HMACSHA512Full 可指定密钥编码与输出格式。
func HMACSHA512Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return hmacOut(data, key, keyFmt, outFmt, sha512.New)
}

func hmacOut(data, key string, keyFmt, outFmt Fmt, newFn func() hash.Hash) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	mac := hmac.New(newFn, keyBytes)
	if _, err = mac.Write([]byte(data)); err != nil {
		return "", err
	}
	return encodeByFmt(mac.Sum(nil), normalizeFmt(outFmt, Hex)), nil
}
