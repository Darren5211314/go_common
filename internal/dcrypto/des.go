package dcrypto

import (
	"crypto/des"
)

func parseDESKeyBytes(key []byte) ([]byte, error) {
	if len(key) != 8 {
		return nil, ErrKeyLen
	}
	return key, nil
}

func parseDES3KeyBytes(key []byte) ([]byte, error) {
	switch len(key) {
	case 24:
		return key, nil
	case 16:
		expanded := make([]byte, 24)
		copy(expanded, key)
		copy(expanded[16:], key[:8])
		return expanded, nil
	default:
		return nil, ErrKeyLen
	}
}

// DESEncryptCBC DES-CBC 加密（不安全，仅兼容旧协议）。
// keyFmt/ivFmt/outFmt/pad 传空则默认：UTF8 / UTF8 / Base64 / PKCS7。
func DESEncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	ivBytes, err := decodeByFmt(iv, normalizeFmt(ivFmt, UTF8))
	if err != nil {
		return "", err
	}
	block, err := des.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptCBC(block, []byte(data), ivBytes, pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// DESDecryptCBC DES-CBC 解密。
// inFmt/keyFmt/ivFmt/pad 传空则默认：Base64 / UTF8 / UTF8 / PKCS7。
func DESDecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDESKeyBytes(keyBytes)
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
	block, err := des.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptCBC(block, raw, ivBytes, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// DESEncryptECB DES-ECB 加密（不安全，仅兼容旧协议）。
// keyFmt/outFmt/pad 传空则默认：UTF8 / Base64 / PKCS7。
func DESEncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	block, err := des.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptECB(block, []byte(data), pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// DESDecryptECB DES-ECB 解密。
// inFmt/keyFmt/pad 传空则默认：Base64 / UTF8 / PKCS7。
func DESDecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDESKeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	block, err := des.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptECB(block, raw, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// DES3EncryptCBC 3DES-CBC 加密（不安全，仅兼容旧协议）。
// keyFmt/ivFmt/outFmt/pad 传空则默认：UTF8 / UTF8 / Base64 / PKCS7。
func DES3EncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDES3KeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	ivBytes, err := decodeByFmt(iv, normalizeFmt(ivFmt, UTF8))
	if err != nil {
		return "", err
	}
	block, err := des.NewTripleDESCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptCBC(block, []byte(data), ivBytes, pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// DES3DecryptCBC 3DES-CBC 解密。
// inFmt/keyFmt/ivFmt/pad 传空则默认：Base64 / UTF8 / UTF8 / PKCS7。
func DES3DecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDES3KeyBytes(keyBytes)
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
	block, err := des.NewTripleDESCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptCBC(block, raw, ivBytes, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// DES3EncryptECB 3DES-ECB 加密（不安全，仅兼容旧协议）。
// keyFmt/outFmt/pad 传空则默认：UTF8 / Base64 / PKCS7。
func DES3EncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDES3KeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	block, err := des.NewTripleDESCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := encryptECB(block, []byte(data), pad)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// DES3DecryptECB 3DES-ECB 解密。
// inFmt/keyFmt/pad 传空则默认：Base64 / UTF8 / PKCS7。
func DES3DecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	keyBytes, err := decodeByFmt(key, normalizeFmt(keyFmt, UTF8))
	if err != nil {
		return "", err
	}
	keyBytes, err = parseDES3KeyBytes(keyBytes)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	block, err := des.NewTripleDESCipher(keyBytes)
	if err != nil {
		return "", err
	}
	out, err := decryptECB(block, raw, pad)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
