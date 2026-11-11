package dcrypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
)

// ErrRSAKey 表示 RSA 密钥 PEM 无法解析。
var ErrRSAKey = errors.New("RSA密钥无效")

// RSAGenerateKeyPair 生成 PEM 格式公钥与私钥；位数小于等于 0 时使用 2048。
func RSAGenerateKeyPair(bits int) (publicKeyPEM, privateKeyPEM string, err error) {
	if bits <= 0 {
		bits = 2048
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return "", "", err
	}
	privBlock := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)}
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubBlock := &pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}
	return string(pem.EncodeToMemory(pubBlock)), string(pem.EncodeToMemory(privBlock)), nil
}

func parsePublicKey(publicKeyPEM string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(publicKeyPEM)))
	if block == nil {
		return nil, ErrRSAKey
	}
	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		// 兼容 PKCS1 公钥
		publicKey, err2 := x509.ParsePKCS1PublicKey(block.Bytes)
		if err2 != nil {
			return nil, err
		}
		return publicKey, nil
	}
	publicKey, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return nil, ErrRSAKey
	}
	return publicKey, nil
}

func parsePrivateKey(privateKeyPEM string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(privateKeyPEM)))
	if block == nil {
		return nil, ErrRSAKey
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		key, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, err
		}
		rsaPrivateKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, ErrRSAKey
		}
		return rsaPrivateKey, nil
	}
	return privateKey, nil
}

// RSAEncrypt 公钥加密（PKCS#1 v1.5），返回密文十六进制。
// 该模式存在 Bleichenbacher 类攻击风险，仅用于兼容旧协议；新数据请用 RSAEncryptOAEP。
func RSAEncrypt(data, publicKeyPEM string) (string, error) {
	publicKey, err := parsePublicKey(publicKeyPEM)
	if err != nil {
		return "", err
	}
	out, err := rsa.EncryptPKCS1v15(rand.Reader, publicKey, []byte(data))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(out), nil
}

// RSADecrypt 私钥解密（PKCS#1 v1.5），密文为十六进制。
// 仅用于兼容旧协议；新数据请用 RSADecryptOAEP。
func RSADecrypt(data, privateKeyPEM string) (string, error) {
	privateKey, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	out, err := rsa.DecryptPKCS1v15(rand.Reader, privateKey, raw)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RSAEncryptOAEP 公钥加密（SHA-256 OAEP），返回密文十六进制。
// 相比 PKCS#1 v1.5 更安全，推荐用于新数据。
func RSAEncryptOAEP(data, publicKeyPEM string) (string, error) {
	publicKey, err := parsePublicKey(publicKeyPEM)
	if err != nil {
		return "", err
	}
	out, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, []byte(data), nil)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(out), nil
}

// RSADecryptOAEP 私钥解密（SHA-256 OAEP），密文为十六进制。
func RSADecryptOAEP(data, privateKeyPEM string) (string, error) {
	privateKey, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	out, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, raw, nil)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RSAEncryptNoPadding 公钥加密（RSA_NO_PADDING，教科书式裸 RSA），返回定长密文十六进制。
//
// 入参 data 为十六进制明文块；长度不足模长时左侧补 0x00，超过模长返回 ErrInvalidData。
// 该模式不做任何填充，仅用于兼容既有协议（如需要自行拼装 PKCS#1 块的场景），
// 绝不可直接用于加密业务数据：相同明文永远得到相同密文，且存在伪造风险。
// 解密结果需由调用方自行去除填充。
func RSAEncryptNoPadding(data, publicKeyPEM string) (string, error) {
	publicKey, err := parsePublicKey(publicKeyPEM)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	keyLen := (publicKey.N.BitLen() + 7) / 8
	if len(raw) > keyLen {
		return "", ErrInvalidData
	}
	padded := make([]byte, keyLen)
	copy(padded[keyLen-len(raw):], raw)

	message := new(big.Int).SetBytes(padded)
	if message.Cmp(publicKey.N) >= 0 {
		return "", ErrInvalidData
	}
	cipherInt := new(big.Int).Exp(message, big.NewInt(int64(publicKey.E)), publicKey.N)
	return hex.EncodeToString(leftPadBytes(cipherInt.Bytes(), keyLen)), nil
}

// RSADecryptNoPadding 私钥解密（RSA_NO_PADDING），返回定长十六进制明文块。
//
// 入参 data 为定长密文十六进制（长度须等于模长）；返回同样定长的十六进制明文块，
// 前导 0x00 与自定义填充均原样保留，由调用方自行解析。
// 仅用于兼容既有协议。
func RSADecryptNoPadding(data, privateKeyPEM string) (string, error) {
	privateKey, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	keyLen := (privateKey.N.BitLen() + 7) / 8
	if len(raw) != keyLen {
		return "", ErrCiphertext
	}
	cipherInt := new(big.Int).SetBytes(raw)
	if cipherInt.Cmp(privateKey.N) >= 0 {
		return "", ErrCiphertext
	}
	message := new(big.Int).Exp(cipherInt, privateKey.D, privateKey.N)
	return hex.EncodeToString(leftPadBytes(message.Bytes(), keyLen)), nil
}

// leftPadBytes 将 bytes 左侧补 0x00 到指定长度；超长时原样返回。
func leftPadBytes(data []byte, size int) []byte {
	if len(data) >= size {
		return data
	}
	padded := make([]byte, size)
	copy(padded[size-len(data):], data)
	return padded
}

// RSASign 私钥签名（SHA256 + PKCS1v15），返回签名十六进制。
func RSASign(data, privateKeyPEM string) (string, error) {
	privateKey, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(data))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(signature), nil
}

// RSAVerify 公钥验签（SHA256 + PKCS1v15）。
func RSAVerify(data, signatureHex, publicKeyPEM string) error {
	publicKey, err := parsePublicKey(publicKeyPEM)
	if err != nil {
		return err
	}
	signature, err := hex.DecodeString(strings.TrimSpace(signatureHex))
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(data))
	return rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, sum[:], signature)
}
