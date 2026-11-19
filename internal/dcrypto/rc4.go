package dcrypto

import (
	"crypto/rc4"
)

// RC4Encrypt RC4 加密（已不安全，仅用于逆向复现旧协议）。
// keyFmt/outFmt 传空则默认：UTF8 / Base64。
func RC4Encrypt(data, key string, keyFmt, outFmt Fmt) (string, error) {
	out, err := rc4Crypt([]byte(data), key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// RC4Decrypt RC4 解密（已不安全，仅用于逆向复现旧协议）。
// inFmt/keyFmt 传空则默认：Base64 / UTF8。
func RC4Decrypt(data, key string, inFmt, keyFmt Fmt) (string, error) {
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	out, err := rc4Crypt(raw, key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func rc4Crypt(data []byte, key string, keyFmt Fmt) ([]byte, error) {
	keyBytes, err := decodeByFmt(key, keyFmt)
	if err != nil {
		return nil, err
	}
	if len(keyBytes) == 0 || len(keyBytes) > 256 {
		return nil, ErrKeyLen
	}
	c, err := rc4.NewCipher(keyBytes)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	c.XORKeyStream(out, data)
	return out, nil
}
