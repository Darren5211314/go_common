package dcrypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/emmansun/gmsm/sm2"
)

// ErrSM2Key 表示 SM2 公钥或私钥格式非法。
var ErrSM2Key = errors.New("SM2密钥无效")

// SM2GenerateKeyPair 生成 SM2 密钥对，返回十六进制公钥（04 开头、65 字节）与私钥（32 字节）。
func SM2GenerateKeyPair() (publicKeyHex, privateKeyHex string, err error) {
	privateKey, err := sm2.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	publicBytes := elliptic.Marshal(sm2.P256(), privateKey.X, privateKey.Y)
	privateBytes := privateKey.D.FillBytes(make([]byte, 32))
	return hex.EncodeToString(publicBytes), hex.EncodeToString(privateBytes), nil
}

// SM2Encrypt 公钥加密（默认 C1C3C2 顺序，与国密标准及主流库一致），返回密文十六进制。
func SM2Encrypt(data, publicKeyHex string) (string, error) {
	publicKey, err := parseSM2PublicKey(publicKeyHex)
	if err != nil {
		return "", err
	}
	cipher, err := sm2.Encrypt(rand.Reader, publicKey, []byte(data), nil)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(cipher), nil
}

// SM2Decrypt 私钥解密（默认 C1C3C2 顺序），密文为十六进制。
func SM2Decrypt(data, privateKeyHex string) (string, error) {
	privateKey, err := parseSM2PrivateKey(privateKeyHex)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	plain, err := sm2.Decrypt(privateKey, raw)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// SM2EncryptC1C2C3 公钥加密，使用旧版 C1C2C3 顺序（部分老系统要求），返回密文十六进制。
func SM2EncryptC1C2C3(data, publicKeyHex string) (string, error) {
	publicKey, err := parseSM2PublicKey(publicKeyHex)
	if err != nil {
		return "", err
	}
	opts := sm2.NewPlainEncrypterOpts(sm2.MarshalUncompressed, sm2.C1C2C3)
	cipher, err := sm2.Encrypt(rand.Reader, publicKey, []byte(data), opts)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(cipher), nil
}

// SM2DecryptC1C2C3 私钥解密，入参为 C1C2C3 顺序的十六进制密文。
func SM2DecryptC1C2C3(data, privateKeyHex string) (string, error) {
	privateKey, err := parseSM2PrivateKey(privateKeyHex)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return "", err
	}
	plain, err := privateKey.Decrypt(rand.Reader, raw, sm2.NewPlainDecrypterOpts(sm2.C1C2C3))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// SM2Sign 私钥签名（SM3 + SM2，默认 UID），返回 ASN.1 DER 签名的十六进制。
func SM2Sign(data, privateKeyHex string) (string, error) {
	privateKey, err := parseSM2PrivateKey(privateKeyHex)
	if err != nil {
		return "", err
	}
	signature, err := privateKey.SignWithSM2(rand.Reader, nil, []byte(data))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(signature), nil
}

// SM2Verify 公钥验签；签名不匹配返回 error。
func SM2Verify(data, signatureHex, publicKeyHex string) error {
	publicKey, err := parseSM2PublicKey(publicKeyHex)
	if err != nil {
		return err
	}
	signature, err := hex.DecodeString(strings.TrimSpace(signatureHex))
	if err != nil {
		return err
	}
	if !sm2.VerifyASN1WithSM2(publicKey, nil, []byte(data), signature) {
		return ErrInvalidData
	}
	return nil
}

// parseSM2PublicKey 解析十六进制公钥（04 开头的未压缩点，65 字节）。
func parseSM2PublicKey(publicKeyHex string) (*ecdsa.PublicKey, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(publicKeyHex))
	if err != nil {
		return nil, err
	}
	publicKey, err := sm2.NewPublicKey(raw)
	if err != nil {
		return nil, ErrSM2Key
	}
	return publicKey, nil
}

// parseSM2PrivateKey 解析十六进制私钥（32 字节）。
func parseSM2PrivateKey(privateKeyHex string) (*sm2.PrivateKey, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(privateKeyHex))
	if err != nil {
		return nil, err
	}
	privateKey, err := sm2.NewPrivateKey(raw)
	if err != nil {
		return nil, ErrSM2Key
	}
	return privateKey, nil
}
