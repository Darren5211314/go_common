package dcrypto

import (
	"errors"
	"testing"
)

const (
	testAESKey = "0123456789abcdef0123456789abcdef" // 32 字节
	testIV     = "000102030405060708090a0b0c0d0e0f" // 16 字节
)

func TestAESRoundTrip(t *testing.T) {
	const plain = "hello 世界 12345"

	cipherText, err := AESEncryptCBC(plain, testAESKey, testIV)
	if err != nil {
		t.Fatal(err)
	}
	got, err := AESDecryptCBC(cipherText, testAESKey, testIV)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("CBC roundtrip=%q", got)
	}

	cipherText, err = AESEncryptECB(plain, testAESKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err = AESDecryptECB(cipherText, testAESKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("ECB roundtrip=%q", got)
	}

	nonce := "0102030405060708090a0b0c"
	cipherText, err = AESEncryptGCM(plain, testAESKey, nonce)
	if err != nil {
		t.Fatal(err)
	}
	got, err = AESDecryptGCM(cipherText, testAESKey, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("GCM roundtrip=%q", got)
	}
}

func TestSM4RoundTrip(t *testing.T) {
	const plain = "sm4 测试"
	key := "0123456789abcdef0123456789abcdef"[:32]

	cipherText, err := SM4EncryptCBC(plain, key, testIV)
	if err != nil {
		t.Fatal(err)
	}
	got, err := SM4DecryptCBC(cipherText, key, testIV)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("SM4 CBC roundtrip=%q", got)
	}
}

func TestSentinelErrors(t *testing.T) {
	if _, err := AESEncryptCBC("x", "0011", testIV); !errors.Is(err, ErrKeyLen) {
		t.Fatalf("want ErrKeyLen, got %v", err)
	}
	if _, err := AESEncryptCBC("x", testAESKey, "0011"); !errors.Is(err, ErrIVLen) {
		t.Fatalf("want ErrIVLen, got %v", err)
	}
}

func TestRSAPKCS1AndOAEP(t *testing.T) {
	publicKey, privateKey, err := RSAGenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}

	const plain = "rsa-data"

	encrypted, err := RSAEncrypt(plain, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RSADecrypt(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("PKCS1 roundtrip=%q", got)
	}

	encrypted, err = RSAEncryptOAEP(plain, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err = RSADecryptOAEP(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("OAEP roundtrip=%q", got)
	}

	signature, err := RSASign(plain, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err = RSAVerify(plain, signature, publicKey); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err = RSAVerify("tampered", signature, publicKey); err == nil {
		t.Fatal("verify should fail for tampered data")
	}
}

// TestRSANoPadding 验证 RSA_NO_PADDING 往返：入参为十六进制明文块，输出定长十六进制。
func TestRSANoPadding(t *testing.T) {
	publicKey, privateKey, err := RSAGenerateKeyPair(2048)
	if err != nil {
		t.Fatal(err)
	}

	const plainHex = "0102030405" // 明文块，左侧会被补 0x00 到模长

	encrypted, err := RSAEncryptNoPadding(plainHex, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(encrypted) != 256*2 {
		t.Fatalf("密文长度=%d，期望 %d", len(encrypted), 256*2)
	}

	decrypted, err := RSADecryptNoPadding(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(decrypted) != 256*2 {
		t.Fatalf("明文块长度=%d，期望 %d", len(decrypted), 256*2)
	}
	if tail := decrypted[len(decrypted)-len(plainHex):]; tail != plainHex {
		t.Fatalf("明文块尾部=%q，期望 %q", tail, plainHex)
	}

	// 长度不等于模长应返回 ErrCiphertext。
	if _, err = RSADecryptNoPadding(plainHex, privateKey); !errors.Is(err, ErrCiphertext) {
		t.Fatalf("期望 ErrCiphertext，实际 %v", err)
	}
}
func TestSm4(t *testing.T) {
	data := "2db3aba1786f1b3b3d38354378e62d9943ff294555bc8109134d87fdda71fb6c0ec2fff26a01c3d94eae855cd1c3fb56b16c3da1148a537984f7db532eeb7048451e208dde143b798533758b9cc315d5148c633064f01754e81468aa257df7dd0e0cf2cd82a7646cb1178fc405dc1f7910b8ce534c684548c68cd814ce210c38d61975104a1f315c2f605031c0fe31bb36b05ef8548df5dce8112246deb8e58b5b03beb0cab2a2f4ef20a75f7bae7f1177a4a608e03720ec68ed4806d1dc799d7b25ba14bc5e90049dded23b282d77fae6df6b09ef263e4ad5de96445fe2cc92278d98408c9b5b32c840ca05b1fdec89aa6f93a00863174015fd94a567cb268501a2c33802f0fed3389c062ef09b27ac43bfc32c5482d131ba0c5bdc01224e770b8b0d1452daa857bcab9abfa96189098be0f9afcd893bcaa89e9e78da5983d207a599a68721363c12ca3a910f80784d2287cfe3fa01adfd1b8705fe4ad324d8d8d2d7ca8080d0aec44f79df9846e8f418a07947c4eb955421fdbd9cea2386c1aa9eef82078983e3153e3c6201686fb3d268f6a4debdcc59ada0c529cbe84588128fbaed49f4ae62e0feba63e4cf73fa6a5ce000675ca98101db166c3ff9e1b60522a4397a9e3c7db000799ccde644e1fae3fdd017f2b32fd48814c43df33e951e4afacab8471ce00321d5e9cb4aca8a8c91a405b2627a7360d6539dd1538064c3b2e366359638a1e6cf17887f2a1429f609d0920ce48b22f029ad5cb6e92472b7a61604bacd54e27cb5b44096ee7a97f1a5df94cb447d5032be55fcf95857a65cf479381d1eb412e686883aafaa7335f85b6ad181b0c14a71393da6401138244cbbb35335227276910dfa45be7fc34bb829f5687fd24d957cb2a769120c4685471a86305e2bc5bd8f577f4f08461546b2ebeff7266d498b01f4ce765099413ddb351bf74d623d56e3d3950fe1aef3fe0a30e7c4928583821d96a9b89fff8b21d781740ffed382e5c3a30d3fc7015fdcc111451524eb6544ff83a3ba6dadce1115fb0eb54623fc9db4182a3b80115592443bf23b9a364a0ed0375654e318f58f5721b905d331e812ee31493556f29237f78ba3e586047d81fe1a78932a9f5a343abd3178ba1947ebadcbf59398baa12dc727d1c1b5fabcbb8fd9e32e97c1cedb686ab2fc1e29058aae23e36e940322b8414b3fdb03ae14e62db5eb36e0fbbf27bdc69e43727a12a8843ffce9e9210af4f088fdbeab89f3c96cbb567f88f651c44f06f9f5bb03c0442d7a807cd6f2304130cf295f4a620d18f47617148524b9b73cfefa2343e37b386321498f52d1889b4b06e56d204887723d90ae621008001b9d7e1f9d9b4e758a70c49f383882d989020214f4f56e061f316953d95d70112448e096a29bf3f569b7deab47525b64ea6cf9e3f83f4dce39ea088e78926b9785924ae03c057a47f5554ca58f40a2b3dace1428f3dc5aedf7148d37a0d2c5eb977acc4c75f4b60578b181a3bcae540915b7049de12686e076cd96992c0895eb81cbac47a4b97a1c3f84d72971c7720a6a"
	key := "BC60B8B9E4FFEFFA219E5AD77F11F9E2"
	ecb, err := SM4DecryptECB(data, key)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(ecb)
}

// TestSM2RoundTrip 验证 SM2 密钥生成、C1C3C2/C1C2C3 加解密与签名验签。
func TestSM2RoundTrip(t *testing.T) {
	publicKey, privateKey, err := SM2GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if len(publicKey) != 130 || publicKey[:2] != "04" {
		t.Fatalf("公钥格式错误：len=%d，前缀=%q", len(publicKey), publicKey[:2])
	}
	if len(privateKey) != 64 {
		t.Fatalf("私钥长度=%d，期望 64", len(privateKey))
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
		t.Fatalf("C1C3C2 roundtrip=%q", got)
	}

	encrypted, err = SM2EncryptC1C2C3(plain, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err = SM2DecryptC1C2C3(encrypted, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("C1C2C3 roundtrip=%q", got)
	}

	signature, err := SM2Sign(plain, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err = SM2Verify(plain, signature, publicKey); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err = SM2Verify("tampered", signature, publicKey); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("篡改后验签期望 ErrInvalidData，实际 %v", err)
	}
	if _, err = SM2Encrypt(plain, "04"); !errors.Is(err, ErrSM2Key) {
		t.Fatalf("非法公钥期望 ErrSM2Key，实际 %v", err)
	}
}

// TestRC4 用标准测试向量验证 RC4：key="Key"(4B6579)，明文 "Plaintext" → bbf316e8d940af0ad3。
func TestRC4(t *testing.T) {
	const (
		keyHex     = "4B6579"
		plain      = "Plaintext"
		wantCipher = "bbf316e8d940af0ad3"
	)

	cipherHex, err := RC4Encrypt(plain, keyHex)
	if err != nil {
		t.Fatal(err)
	}
	if cipherHex != wantCipher {
		t.Fatalf("RC4 密文=%s，期望 %s", cipherHex, wantCipher)
	}
	got, err := RC4Decrypt(cipherHex, keyHex)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("RC4 roundtrip=%q", got)
	}
	if _, err = RC4Encrypt(plain, ""); !errors.Is(err, ErrKeyLen) {
		t.Fatalf("空 key 期望 ErrKeyLen，实际 %v", err)
	}
}
