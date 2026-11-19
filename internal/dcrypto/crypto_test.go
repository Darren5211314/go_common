package dcrypto

import (
	"errors"
	"strings"
	"testing"
)

func TestAESCryptoJSVector(t *testing.T) {
	// 对照 xm_login_js AES_Encrypt("13800138000","Ab12Cd34Ef56Gh78","0102030405060708")
	got, err := AESEncryptCBC("13800138000", "Ab12Cd34Ef56Gh78", "0102030405060708", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "6N34BuXvzskbe/I2QS2FRg=="
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
	plain, err := AESDecryptCBC(got, "Ab12Cd34Ef56Gh78", "0102030405060708", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if plain != "13800138000" {
		t.Fatalf("decrypt=%q", plain)
	}
}

func TestAESRoundTripHex(t *testing.T) {
	const plain = "hello 世界 12345"
	keyHex := "0123456789abcdef0123456789abcdef"
	ivHex := "000102030405060708090a0b0c0d0e0f"

	cipherText, err := AESEncryptCBC(plain, keyHex, ivHex, Hex, Hex, Hex, PKCS7)
	if err != nil {
		t.Fatal(err)
	}
	got, err := AESDecryptCBC(cipherText, keyHex, ivHex, Hex, Hex, Hex, PKCS7)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("CBC hex roundtrip=%q", got)
	}
}

func TestAESZeroPadding(t *testing.T) {
	key := "0123456789abcdef"
	iv := "0001020304050607"
	plain := "12345"
	cipherText, err := AESEncryptCBC(plain, key, iv, UTF8, UTF8, Base64, Zero)
	if err != nil {
		t.Fatal(err)
	}
	got, err := AESDecryptCBC(cipherText, key, iv, Base64, UTF8, UTF8, Zero)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("zero pad roundtrip=%q", got)
	}
}

func TestSentinelErrors(t *testing.T) {
	if _, err := AESEncryptCBC("x", "short", "0102030405060708", "", "", "", ""); !errors.Is(err, ErrKeyLen) {
		t.Fatalf("want ErrKeyLen, got %v", err)
	}
	if _, err := AESEncryptCBC("x", "0123456789abcdef", "00", UTF8, UTF8, Base64, PKCS7); !errors.Is(err, ErrIVLen) {
		t.Fatalf("want ErrIVLen, got %v", err)
	}
}

func TestRSAPKCS1AndOAEP(t *testing.T) {
	publicKey, privateKey, err := RSAGenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	const plain = "rsa-data"

	encrypted, err := RSAEncrypt(plain, publicKey, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := RSADecrypt(encrypted, privateKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("PKCS1 roundtrip=%q", got)
	}

	encrypted, err = RSAEncryptOAEP(plain, publicKey, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err = RSADecryptOAEP(encrypted, privateKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("OAEP roundtrip=%q", got)
	}

	signature, err := RSASign(plain, privateKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = RSAVerify(plain, signature, publicKey, ""); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestRSARawSPKI(t *testing.T) {
	raw := "MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCYEVrK/4Mahiv0pUJgTybx4J9P5dUT/Y0PuwMbk+gMU+jrZnBiXGv6/hCH1avIhoBcE535F8nJQQN3UavZdFkYidsoXuEnat3+eVTp3FslyhRwIBDF09v4vDhRtxFOT+R7uH7h/mzmyA2/+lfIMWGIrffXprYizbV76+YQKhoqFQIDAQAB"
	out, err := RSAEncrypt("test", raw, "")
	if err != nil {
		t.Fatal(err)
	}
	if out == "" || strings.Contains(out, " ") {
		t.Fatalf("bad cipher: %q", out)
	}
	pemKey := RSANormalizeKey(raw)
	if !strings.Contains(pemKey, "BEGIN PUBLIC KEY") {
		t.Fatalf("normalize failed: %s", pemKey)
	}
}

func TestRSANoPadding(t *testing.T) {
	publicKey, privateKey, err := RSAGenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}
	const plainHex = "0102030405"
	encrypted, err := RSAEncryptNoPadding(plainHex, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(encrypted) != 256*2 {
		t.Fatalf("密文长度=%d", len(encrypted))
	}
	decrypted, err := RSADecryptNoPadding(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if tail := decrypted[len(decrypted)-len(plainHex):]; tail != plainHex {
		t.Fatalf("尾部=%q", tail)
	}
}

func TestSM4RoundTrip(t *testing.T) {
	const plain = "sm4 测试"
	key := "0123456789abcdef"
	iv := string([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	cipherText, err := SM4EncryptCBC(plain, key, iv, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := SM4DecryptCBC(cipherText, key, iv, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("SM4 CBC=%q", got)
	}
}

func TestSM4DecryptECBHexLegacy(t *testing.T) {
	data := "2db3aba1786f1b3b3d38354378e62d9943ff294555bc8109134d87fdda71fb6c"
	key := "BC60B8B9E4FFEFFA219E5AD77F11F9E2"
	_, err := SM4DecryptECB(data, key, Hex, Hex, PKCS7)
	if err != nil {
		t.Log(err)
	}
}

func TestRC4(t *testing.T) {
	cipherHex, err := RC4Encrypt("Plaintext", "Key", UTF8, Hex)
	if err != nil {
		t.Fatal(err)
	}
	if cipherHex != "bbf316e8d940af0ad3" {
		t.Fatalf("RC4=%s", cipherHex)
	}
	got, err := RC4Decrypt(cipherHex, "Key", Hex, UTF8)
	if err != nil {
		t.Fatal(err)
	}
	if got != "Plaintext" {
		t.Fatalf("roundtrip=%q", got)
	}
}

func TestSM2RoundTrip(t *testing.T) {
	publicKey, privateKey, err := SM2GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	const plain = "sm2 测试数据"
	encrypted, err := SM2Encrypt(plain, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err := SM2Decrypt(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("C1C3C2=%q", got)
	}
}

func TestHashFormats(t *testing.T) {
	if MD5("123456", "") != "e10adc3949ba59abbe56e057f20f883e" {
		t.Fatal(MD5("123456", ""))
	}
	if MD5("123456", Upper) != "E10ADC3949BA59ABBE56E057F20F883E" {
		t.Fatal(MD5("123456", Upper))
	}
	if MD5("123456", Base64) == "" {
		t.Fatal("empty base64")
	}
}

func TestHMACDefault(t *testing.T) {
	got, err := HMACSHA256("data", "key", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 64 {
		t.Fatalf("hmac len=%d", len(got))
	}
}
