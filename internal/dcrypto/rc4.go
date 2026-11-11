package dcrypto

import (
	"crypto/rc4"
	"encoding/hex"
	"strings"
)

// RC4 加密与解密使用同一运算：RC4Encrypt 与 RC4Decrypt 互为逆操作。
//
// 警告：RC4 已被证明不安全（存在偏置与相关密钥攻击），仅用于逆向复现旧协议，
// 不可用于保护真实数据。

// RC4Encrypt 以十六进制 key 对明文做 RC4 加密，返回密文十六进制。
func RC4Encrypt(data, keyHex string) (string, error) {
	out, err := rc4Crypt([]byte(data), keyHex)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(out), nil
}

// RC4Decrypt 以十六进制 key 对十六进制密文做 RC4 解密，返回明文字符串。
func RC4Decrypt(data, keyHex string) (string, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	out, err := rc4Crypt(raw, keyHex)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// rc4Crypt 执行 RC4 加解密（流密码，同一操作），返回原始字节。
func rc4Crypt(data []byte, keyHex string) ([]byte, error) {
	key, err := hex.DecodeString(strings.TrimSpace(keyHex))
	if err != nil {
		return nil, err
	}
	if len(key) == 0 || len(key) > 256 {
		return nil, ErrKeyLen
	}
	cipher, err := rc4.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.XORKeyStream(out, data)
	return out, nil
}
