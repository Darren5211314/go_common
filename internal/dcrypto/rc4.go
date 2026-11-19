package dcrypto

import (
	"crypto/rc4"
)

// RC4 加密与解密使用同一运算。
// 警告：RC4 已不安全，仅用于逆向复现旧协议。

// RC4Encrypt UTF-8 密钥加密，返回 Base64 密文。
func RC4Encrypt(data, key string) (string, error) {
	return RC4EncryptFull(data, key, UTF8, Base64)
}

// RC4Decrypt Base64 密文 + UTF-8 密钥解密。
func RC4Decrypt(data, key string) (string, error) {
	return RC4DecryptFull(data, key, Base64, UTF8)
}

// RC4EncryptFull RC4 加密（可指定编码）。
func RC4EncryptFull(data, key string, keyFmt, outFmt Fmt) (string, error) {
	out, err := rc4Crypt([]byte(data), key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// RC4DecryptFull RC4 解密（可指定编码）。
func RC4DecryptFull(data, key string, inFmt, keyFmt Fmt) (string, error) {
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
