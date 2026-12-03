package dnetwork

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dcrypto"
)

type envelope struct {
	A string `json:"a"`
	B string `json:"b"`
}

func normalizeKey(s string, size int) string {
	b := []byte(s)
	if len(b) >= size {
		return string(b[:size])
	}
	out := make([]byte, size)
	copy(out, b)
	return string(out)
}

func normalizeAESKey(key string) string {
	kb := []byte(key)
	switch {
	case len(kb) >= 32:
		return string(kb[:32])
	case len(kb) >= 24:
		return string(kb[:24])
	default:
		return normalizeKey(key, 16)
	}
}

func signA(a, key string) string {
	return dcrypto.MD5(a+key, dcrypto.Upper)
}

// encryptBody 按模式打包请求体。
func encryptBody(mode string, plain []byte, key, secret string) ([]byte, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" || mode == "plain" {
		return plain, nil
	}
	if mode == "rsa" {
		return encryptRSAHybridRequest(plain, key)
	}
	if mode != "aes" && mode != "sm4" {
		return nil, errors.New("不支持的加密模式: " + mode)
	}
	k, iv := key, secret
	if mode == "sm4" {
		k = normalizeKey(key, 16)
		iv = normalizeKey(secret, 16)
	} else {
		k = normalizeAESKey(key)
		iv = normalizeKey(secret, 16)
	}
	var (
		cipherB64 string
		err       error
	)
	if mode == "sm4" {
		cipherB64, err = dcrypto.SM4EncryptCBC(string(plain), k, iv, "", "", "", "")
	} else {
		cipherB64, err = dcrypto.AESEncryptCBC(string(plain), k, iv, "", "", "", "")
	}
	if err != nil {
		return nil, err
	}
	env := envelope{A: cipherB64, B: signA(cipherB64, key)}
	return json.Marshal(env)
}

// decryptBody 按模式解包响应体。
func decryptBody(mode string, raw []byte, key, secret string) ([]byte, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" || mode == "plain" {
		return raw, nil
	}
	if mode == "rsa" {
		return decryptRSAHybridResponse(raw, key)
	}
	if mode != "aes" && mode != "sm4" {
		return nil, errors.New("不支持的加密模式: " + mode)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil || env.A == "" {
		return nil, errors.New("加密包格式错误")
	}
	if !strings.EqualFold(env.B, signA(env.A, key)) {
		return nil, errors.New("加密签名校验失败")
	}
	k, iv := key, secret
	if mode == "sm4" {
		k = normalizeKey(key, 16)
		iv = normalizeKey(secret, 16)
	} else {
		k = normalizeAESKey(key)
		iv = normalizeKey(secret, 16)
	}
	var (
		plain string
		err   error
	)
	if mode == "sm4" {
		plain, err = dcrypto.SM4DecryptCBC(env.A, k, iv, "", "", "", "")
	} else {
		plain, err = dcrypto.AESDecryptCBC(env.A, k, iv, "", "", "", "")
	}
	if err != nil {
		return nil, err
	}
	return []byte(plain), nil
}

const aes192KeyLen = 24

func encryptRSAHybridRequest(plain []byte, pubPEM string) ([]byte, error) {
	pub, err := parseRSAPublicKey(pubPEM)
	if err != nil {
		return nil, err
	}
	aesKey := make([]byte, aes192KeyLen)
	if _, err := rand.Read(aesKey); err != nil {
		return nil, err
	}
	cipherBytes, err := aes192CBCEncrypt(plain, aesKey)
	if err != nil {
		return nil, err
	}
	wrapped, err := rsa.EncryptPKCS1v15(rand.Reader, pub, aesKey)
	if err != nil {
		return nil, err
	}
	env := envelope{
		A: base64.StdEncoding.EncodeToString(cipherBytes),
		B: base64.StdEncoding.EncodeToString(wrapped),
	}
	return json.Marshal(env)
}

func decryptRSAHybridResponse(raw []byte, pubPEM string) ([]byte, error) {
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil || env.A == "" || env.B == "" {
		return nil, errors.New("加密包格式错误")
	}
	pub, err := parseRSAPublicKey(pubPEM)
	if err != nil {
		return nil, err
	}
	wrapped, err := base64.StdEncoding.DecodeString(env.B)
	if err != nil {
		return nil, errors.New("解密失败")
	}
	aesKey, err := rsaPublicDecrypt(pub, wrapped)
	if err != nil || len(aesKey) != aes192KeyLen {
		return nil, errors.New("解密失败")
	}
	cipherBytes, err := base64.StdEncoding.DecodeString(env.A)
	if err != nil {
		return nil, errors.New("解密失败")
	}
	return aes192CBCDecrypt(cipherBytes, aesKey)
}

func parseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	pemStr = dcrypto.RSANormalizeKey(pemStr)
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("RSA 公钥 PEM 无效")
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, errors.New("RSA 公钥解析失败")
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("RSA 公钥类型错误")
	}
	return key, nil
}

func aes192CBCEncrypt(plain, key24 []byte) ([]byte, error) {
	if len(key24) != aes192KeyLen {
		return nil, errors.New("AES-192 密钥须为 24 字节")
	}
	block, err := aes.NewCipher(key24)
	if err != nil {
		return nil, err
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	padded := append(plain, bytesRepeat(byte(pad), pad)...)
	out := make([]byte, len(padded))
	iv := make([]byte, aes.BlockSize)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
	return out, nil
}

func aes192CBCDecrypt(cipherBytes, key24 []byte) ([]byte, error) {
	if len(key24) != aes192KeyLen || len(cipherBytes) == 0 || len(cipherBytes)%aes.BlockSize != 0 {
		return nil, errors.New("解密失败")
	}
	block, err := aes.NewCipher(key24)
	if err != nil {
		return nil, err
	}
	plain := make([]byte, len(cipherBytes))
	iv := make([]byte, aes.BlockSize)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, cipherBytes)
	pad := int(plain[len(plain)-1])
	if pad < 1 || pad > aes.BlockSize || pad > len(plain) {
		return nil, errors.New("解密失败")
	}
	for i := 0; i < pad; i++ {
		if plain[len(plain)-1-i] != byte(pad) {
			return nil, errors.New("解密失败")
		}
	}
	return plain[:len(plain)-pad], nil
}

func bytesRepeat(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

func rsaPublicDecrypt(pub *rsa.PublicKey, sig []byte) ([]byte, error) {
	k := (pub.N.BitLen() + 7) / 8
	if k < 11 || len(sig) != k {
		return nil, fmt.Errorf("bad rsa block")
	}
	c := new(big.Int).SetBytes(sig)
	e := big.NewInt(int64(pub.E))
	m := new(big.Int).Exp(c, e, pub.N)
	em := leftPad(m.Bytes(), k)
	return unLeftPad(em), nil
}

func leftPad(input []byte, size int) []byte {
	n := len(input)
	if n > size {
		n = size
	}
	out := make([]byte, size)
	copy(out[len(out)-n:], input)
	return out
}

func unLeftPad(input []byte) []byte {
	if len(input) < 11 || input[0] != 0x00 || input[1] != 0x01 {
		return nil
	}
	i := 2
	for i < len(input) && input[i] == 0xff {
		i++
	}
	if i == 2 || i >= len(input) || input[i] != 0x00 {
		return nil
	}
	out := make([]byte, len(input)-i-1)
	copy(out, input[i+1:])
	return out
}
