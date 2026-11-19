package dcrypto

import (
	"crypto/aes"
	"crypto/cipher"
)

func parseAESKeyBytes(key []byte) ([]byte, error) {
	keyLen := len(key)
	if keyLen != 16 && keyLen != 24 && keyLen != 32 {
		return nil, ErrKeyLen
	}
	return key, nil
}

// AESEncryptCBC AES-CBC 加密。
// keyFmt/ivFmt/outFmt/pad 传空则默认：UTF8 / UTF8 / Base64 / PKCS7。
func AESEncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	ivBytes, err := decodeByFmt(iv, normalizeFmt(ivFmt, UTF8))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptCBC(block, []byte(data), ivBytes, pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// AESDecryptCBC AES-CBC 解密。
// inFmt/keyFmt/ivFmt/pad 传空则默认：Base64 / UTF8 / UTF8 / PKCS7。
func AESDecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	ivBytes, err := decodeByFmt(iv, normalizeFmt(ivFmt, UTF8))
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptCBC(block, raw, ivBytes, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// AESEncryptECB AES-ECB 加密（不安全，仅兼容旧协议）。
// keyFmt/outFmt/pad 传空则默认：UTF8 / Base64 / PKCS7。
func AESEncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptECB(block, []byte(data), pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// AESDecryptECB AES-ECB 解密。
// inFmt/keyFmt/pad 传空则默认：Base64 / UTF8 / PKCS7。
func AESDecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptECB(block, raw, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// AESEncryptGCM AES-GCM 加密，返回「密文||tag」。
// keyFmt/nonceFmt/outFmt 传空则默认：UTF8 / UTF8 / Base64。
func AESEncryptGCM(data, key, nonce string, keyFmt, nonceFmt, outFmt Fmt) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	nonceBytes, err := decodeByFmt(nonce, normalizeFmt(nonceFmt, UTF8))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	aead, err := newGCM(block, len(nonceBytes))
	if err != nil {
		return "", err
	}
	sealed := aead.Seal(nil, nonceBytes, []byte(data), nil)
	return encodeByFmt(sealed, normalizeFmt(outFmt, Base64)), nil
}

// AESDecryptGCM AES-GCM 解密，密文为「密文||tag」。
// inFmt/keyFmt/nonceFmt 传空则默认：Base64 / UTF8 / UTF8。
func AESDecryptGCM(data, key, nonce string, inFmt, keyFmt, nonceFmt Fmt) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseAESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	nonceBytes, err := decodeByFmt(nonce, normalizeFmt(nonceFmt, UTF8))
	if err != nil {
		return "", err
	}
	sealed, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	aead, err := newGCM(block, len(nonceBytes))
	if err != nil {
		return "", err
	}
	out, err := aead.Open(nil, nonceBytes, sealed, nil)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func newGCM(block cipher.Block, nonceLen int) (cipher.AEAD, error) {
	if nonceLen == 12 {
		return cipher.NewGCM(block)
	}
	if nonceLen < 1 {
		return nil, ErrIVLen
	}
	return cipher.NewGCMWithNonceSize(block, nonceLen)
}
