package dcrypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
)

// ErrRSAKey 表示 RSA 密钥无法解析。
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

// RSANormalizeKey 规范化密钥：已是 PEM 则原样；否则按裸 Base64 包 PUBLIC/PRIVATE KEY 头。
// 覆盖 JSEncrypt setPublicKey("MIGf...") 这类输入。
func RSANormalizeKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	if strings.Contains(key, "BEGIN ") {
		return key
	}
	// 去掉空白后尝试 Base64 解码，按长度粗分公钥/私钥
	compact := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, key)
	raw, err := base64.StdEncoding.DecodeString(compact)
	if err != nil {
		return key
	}
	// 优先按公钥解析
	if _, err = x509.ParsePKIXPublicKey(raw); err == nil {
		return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: raw}))
	}
	if _, err = x509.ParsePKCS1PublicKey(raw); err == nil {
		return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: raw}))
	}
	if _, err = x509.ParsePKCS8PrivateKey(raw); err == nil {
		return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}))
	}
	if _, err = x509.ParsePKCS1PrivateKey(raw); err == nil {
		return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: raw}))
	}
	// 解析失败仍包成 PUBLIC KEY，交给后续报错
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: raw}))
}

func parsePublicKey(publicKey string) (*rsa.PublicKey, error) {
	pemText := RSANormalizeKey(publicKey)
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil, ErrRSAKey
	}
	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		publicKeyPKCS1, err2 := x509.ParsePKCS1PublicKey(block.Bytes)
		if err2 != nil {
			return nil, err
		}
		return publicKeyPKCS1, nil
	}
	publicKeyRSA, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return nil, ErrRSAKey
	}
	return publicKeyRSA, nil
}

func parsePrivateKey(privateKey string) (*rsa.PrivateKey, error) {
	pemText := RSANormalizeKey(privateKey)
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return nil, ErrRSAKey
	}
	privateKeyRSA, err := x509.ParsePKCS1PrivateKey(block.Bytes)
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
	return privateKeyRSA, nil
}

// RSAEncrypt 公钥加密（PKCS#1 v1.5），返回 Base64；密钥支持 PEM 或裸 SPKI。
func RSAEncrypt(data, publicKey string) (string, error) {
	return RSAEncryptFull(data, publicKey, Base64)
}

// RSADecrypt 私钥解密（PKCS#1 v1.5），密文为 Base64。
func RSADecrypt(data, privateKey string) (string, error) {
	return RSADecryptFull(data, privateKey, Base64)
}

// RSAEncryptFull 公钥加密（PKCS#1 v1.5），可指定密文输出格式。
func RSAEncryptFull(data, publicKey string, outFmt Fmt) (string, error) {
	pub, err := parsePublicKey(publicKey)
	if err != nil {
		return "", err
	}
	out, err := rsa.EncryptPKCS1v15(rand.Reader, pub, []byte(data))
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// RSADecryptFull 私钥解密（PKCS#1 v1.5），可指定密文输入格式。
func RSADecryptFull(data, privateKey string, inFmt Fmt) (string, error) {
	priv, err := parsePrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	out, err := rsa.DecryptPKCS1v15(rand.Reader, priv, raw)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RSAEncryptOAEP 公钥加密（SHA-256 OAEP），返回 Base64。
func RSAEncryptOAEP(data, publicKey string) (string, error) {
	return RSAEncryptOAEPFull(data, publicKey, Base64)
}

// RSADecryptOAEP 私钥解密（SHA-256 OAEP），密文为 Base64。
func RSADecryptOAEP(data, privateKey string) (string, error) {
	return RSADecryptOAEPFull(data, privateKey, Base64)
}

// RSAEncryptOAEPFull 公钥加密（SHA-256 OAEP），可指定输出格式。
func RSAEncryptOAEPFull(data, publicKey string, outFmt Fmt) (string, error) {
	pub, err := parsePublicKey(publicKey)
	if err != nil {
		return "", err
	}
	out, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, []byte(data), nil)
	if err != nil {
		return "", err
	}
	return encodeByFmt(out, normalizeFmt(outFmt, Base64)), nil
}

// RSADecryptOAEPFull 私钥解密（SHA-256 OAEP），可指定密文输入格式。
func RSADecryptOAEPFull(data, privateKey string, inFmt Fmt) (string, error) {
	priv, err := parsePrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, normalizeFmt(inFmt, Base64))
	if err != nil {
		return "", err
	}
	out, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, raw, nil)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RSAEncryptNoPadding 裸 RSA 加密：data 为 hex 明文块，返回 hex 定长密文。
func RSAEncryptNoPadding(data, publicKey string) (string, error) {
	pub, err := parsePublicKey(publicKey)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, Hex)
	if err != nil {
		return "", err
	}
	keyLen := (pub.N.BitLen() + 7) / 8
	if len(raw) > keyLen {
		return "", ErrInvalidData
	}
	padded := make([]byte, keyLen)
	copy(padded[keyLen-len(raw):], raw)
	message := new(big.Int).SetBytes(padded)
	if message.Cmp(pub.N) >= 0 {
		return "", ErrInvalidData
	}
	cipherInt := new(big.Int).Exp(message, big.NewInt(int64(pub.E)), pub.N)
	return encodeByFmt(leftPadBytes(cipherInt.Bytes(), keyLen), Hex), nil
}

// RSADecryptNoPadding 裸 RSA 解密：hex 定长密文 → hex 定长明文块。
func RSADecryptNoPadding(data, privateKey string) (string, error) {
	priv, err := parsePrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	raw, err := decodeByFmt(data, Hex)
	if err != nil {
		return "", err
	}
	keyLen := (priv.N.BitLen() + 7) / 8
	if len(raw) != keyLen {
		return "", ErrCiphertext
	}
	cipherInt := new(big.Int).SetBytes(raw)
	if cipherInt.Cmp(priv.N) >= 0 {
		return "", ErrCiphertext
	}
	message := new(big.Int).Exp(cipherInt, priv.D, priv.N)
	return encodeByFmt(leftPadBytes(message.Bytes(), keyLen), Hex), nil
}

func leftPadBytes(data []byte, size int) []byte {
	if len(data) >= size {
		return data
	}
	padded := make([]byte, size)
	copy(padded[size-len(data):], data)
	return padded
}

// RSASign 私钥签名（SHA256 + PKCS1v15），返回 Base64。
func RSASign(data, privateKey string) (string, error) {
	return RSASignFull(data, privateKey, Base64)
}

// RSAVerify 公钥验签；签名默认 Base64。
func RSAVerify(data, signature, publicKey string) error {
	return RSAVerifyFull(data, signature, publicKey, Base64)
}

// RSASignFull 私钥签名，可指定签名输出格式。
func RSASignFull(data, privateKey string, outFmt Fmt) (string, error) {
	priv, err := parsePrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(data))
	signature, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return encodeByFmt(signature, normalizeFmt(outFmt, Base64)), nil
}

// RSAVerifyFull 公钥验签，可指定签名输入格式。
func RSAVerifyFull(data, signature, publicKey string, sigFmt Fmt) error {
	pub, err := parsePublicKey(publicKey)
	if err != nil {
		return err
	}
	sig, err := decodeByFmt(signature, normalizeFmt(sigFmt, Base64))
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(data))
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig)
}
