package dcrypto

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"hash"
)

// HMACSHA1 HMAC-SHA1。keyFmt/outFmt 传空则默认：UTF8 / Hex。
func HMACSHA1(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return hmacOut(data, key, keyFmt, outFmt, sha1.New)
}

// HMACSHA256 HMAC-SHA256。keyFmt/outFmt 传空则默认：UTF8 / Hex。
func HMACSHA256(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return hmacOut(data, key, keyFmt, outFmt, sha256.New)
}

// HMACSHA512 HMAC-SHA512。keyFmt/outFmt 传空则默认：UTF8 / Hex。
func HMACSHA512(data, key string, keyFmt, outFmt Fmt) (string, error) {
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
