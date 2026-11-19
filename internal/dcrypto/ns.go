package dcrypto

// AESNS AES 加解密命名空间。
// 空参数默认：密钥/IV=UTF8，密文=Base64，填充=PKCS7（对齐 CryptoJS）。
type AESNS struct{}

// EncryptCBC AES-CBC 加密。keyFmt/ivFmt/outFmt/pad 传空用默认。
func (AESNS) EncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return AESEncryptCBC(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}

// DecryptCBC AES-CBC 解密。inFmt/keyFmt/ivFmt/pad 传空用默认。
func (AESNS) DecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return AESDecryptCBC(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}

// EncryptECB AES-ECB 加密（不安全，仅兼容旧协议）。
func (AESNS) EncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return AESEncryptECB(data, key, keyFmt, outFmt, pad)
}

// DecryptECB AES-ECB 解密。
func (AESNS) DecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return AESDecryptECB(data, key, inFmt, keyFmt, pad)
}

// EncryptGCM AES-GCM 加密，返回「密文||tag」。
func (AESNS) EncryptGCM(data, key, nonce string, keyFmt, nonceFmt, outFmt Fmt) (string, error) {
	return AESEncryptGCM(data, key, nonce, keyFmt, nonceFmt, outFmt)
}

// DecryptGCM AES-GCM 解密，密文为「密文||tag」。
func (AESNS) DecryptGCM(data, key, nonce string, inFmt, keyFmt, nonceFmt Fmt) (string, error) {
	return AESDecryptGCM(data, key, nonce, inFmt, keyFmt, nonceFmt)
}

// DESNS DES 加解密命名空间（不安全，仅兼容旧协议）。
type DESNS struct{}

// EncryptCBC DES-CBC 加密。
func (DESNS) EncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return DESEncryptCBC(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}

// DecryptCBC DES-CBC 解密。
func (DESNS) DecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return DESDecryptCBC(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}

// EncryptECB DES-ECB 加密。
func (DESNS) EncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return DESEncryptECB(data, key, keyFmt, outFmt, pad)
}

// DecryptECB DES-ECB 解密。
func (DESNS) DecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return DESDecryptECB(data, key, inFmt, keyFmt, pad)
}

// DES3NS 3DES 加解密命名空间（不安全，仅兼容旧协议）。
type DES3NS struct{}

// EncryptCBC 3DES-CBC 加密。
func (DES3NS) EncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return DES3EncryptCBC(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}

// DecryptCBC 3DES-CBC 解密。
func (DES3NS) DecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return DES3DecryptCBC(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}

// EncryptECB 3DES-ECB 加密。
func (DES3NS) EncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return DES3EncryptECB(data, key, keyFmt, outFmt, pad)
}

// DecryptECB 3DES-ECB 解密。
func (DES3NS) DecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return DES3DecryptECB(data, key, inFmt, keyFmt, pad)
}

// HashNS 摘要算法命名空间。outFmt 传空则小写 Hex；大写用 Upper，也可用 Base64。
type HashNS struct{}

// MD5 计算 MD5。outFmt 传空 → 小写 hex。
func (HashNS) MD5(data string, outFmt Fmt) string { return MD5(data, outFmt) }

// SHA1 计算 SHA1。outFmt 传空 → 小写 hex。
func (HashNS) SHA1(data string, outFmt Fmt) string { return SHA1(data, outFmt) }

// SHA256 计算 SHA256。outFmt 传空 → 小写 hex。
func (HashNS) SHA256(data string, outFmt Fmt) string { return SHA256(data, outFmt) }

// SHA512 计算 SHA512。outFmt 传空 → 小写 hex。
func (HashNS) SHA512(data string, outFmt Fmt) string { return SHA512(data, outFmt) }

// SM3 计算国密 SM3。outFmt 传空 → 小写 hex。
func (HashNS) SM3(data string, outFmt Fmt) string { return SM3(data, outFmt) }

// HMACNS HMAC 命名空间。keyFmt/outFmt 传空则默认：UTF8 / Hex。
type HMACNS struct{}

// SHA1 HMAC-SHA1。
func (HMACNS) SHA1(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA1(data, key, keyFmt, outFmt)
}

// SHA256 HMAC-SHA256。
func (HMACNS) SHA256(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA256(data, key, keyFmt, outFmt)
}

// SHA512 HMAC-SHA512。
func (HMACNS) SHA512(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA512(data, key, keyFmt, outFmt)
}

// CRCNS CRC 校验命名空间。
type CRCNS struct{}

// CRC32 计算 CRC32。
func (CRCNS) CRC32(data string) uint32 { return crc32Of(data) }

// CRC64 计算 CRC64。
func (CRCNS) CRC64(data string) uint64 { return crc64Of(data) }

// RSANS RSA 命名空间。密文/签名 Fmt 传空则默认 Base64；密钥支持 PEM 或裸 SPKI/PKCS8 Base64。
type RSANS struct{}

// GenerateKeyPair 生成 PEM 公私钥；bits≤0 时用 2048。
func (RSANS) GenerateKeyPair(bits int) (publicKeyPEM, privateKeyPEM string, err error) {
	return RSAGenerateKeyPair(bits)
}

// NormalizeKey 规范化密钥（裸 Base64 → PEM）。
func (RSANS) NormalizeKey(key string) string { return RSANormalizeKey(key) }

// Encrypt 公钥加密（PKCS#1 v1.5）。outFmt 传空 → Base64。
func (RSANS) Encrypt(data, publicKey string, outFmt Fmt) (string, error) {
	return RSAEncrypt(data, publicKey, outFmt)
}

// Decrypt 私钥解密（PKCS#1 v1.5）。inFmt 传空 → Base64。
func (RSANS) Decrypt(data, privateKey string, inFmt Fmt) (string, error) {
	return RSADecrypt(data, privateKey, inFmt)
}

// EncryptOAEP 公钥加密（SHA-256 OAEP）。outFmt 传空 → Base64。
func (RSANS) EncryptOAEP(data, publicKey string, outFmt Fmt) (string, error) {
	return RSAEncryptOAEP(data, publicKey, outFmt)
}

// DecryptOAEP 私钥解密（SHA-256 OAEP）。inFmt 传空 → Base64。
func (RSANS) DecryptOAEP(data, privateKey string, inFmt Fmt) (string, error) {
	return RSADecryptOAEP(data, privateKey, inFmt)
}

// EncryptNoPadding 裸 RSA 加密（hex 块进、hex 块出）。
func (RSANS) EncryptNoPadding(data, publicKey string) (string, error) {
	return RSAEncryptNoPadding(data, publicKey)
}

// DecryptNoPadding 裸 RSA 解密（hex 块进、hex 块出）。
func (RSANS) DecryptNoPadding(data, privateKey string) (string, error) {
	return RSADecryptNoPadding(data, privateKey)
}

// Sign 私钥签名（SHA256+PKCS1v15）。outFmt 传空 → Base64。
func (RSANS) Sign(data, privateKey string, outFmt Fmt) (string, error) {
	return RSASign(data, privateKey, outFmt)
}

// Verify 公钥验签。sigFmt 传空 → Base64。
func (RSANS) Verify(data, signature, publicKey string, sigFmt Fmt) error {
	return RSAVerify(data, signature, publicKey, sigFmt)
}

// SM4NS 国密 SM4 命名空间。空参数默认同 AES。
type SM4NS struct{}

// EncryptCBC SM4-CBC 加密。
func (SM4NS) EncryptCBC(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return SM4EncryptCBC(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}

// DecryptCBC SM4-CBC 解密。
func (SM4NS) DecryptCBC(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return SM4DecryptCBC(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}

// EncryptECB SM4-ECB 加密（不安全，仅兼容旧协议）。
func (SM4NS) EncryptECB(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return SM4EncryptECB(data, key, keyFmt, outFmt, pad)
}

// DecryptECB SM4-ECB 解密。
func (SM4NS) DecryptECB(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return SM4DecryptECB(data, key, inFmt, keyFmt, pad)
}

// EncryptGCM SM4-GCM 加密，返回「密文||tag」。
func (SM4NS) EncryptGCM(data, key, nonce string, keyFmt, nonceFmt, outFmt Fmt) (string, error) {
	return SM4EncryptGCM(data, key, nonce, keyFmt, nonceFmt, outFmt)
}

// DecryptGCM SM4-GCM 解密。
func (SM4NS) DecryptGCM(data, key, nonce string, inFmt, keyFmt, nonceFmt Fmt) (string, error) {
	return SM4DecryptGCM(data, key, nonce, inFmt, keyFmt, nonceFmt)
}

// SM2NS 国密 SM2（密钥/密文/签名仍为十六进制，与国密工具链一致）。
type SM2NS struct{}

// GenerateKeyPair 生成 SM2 公私钥（hex）。
func (SM2NS) GenerateKeyPair() (publicKeyHex, privateKeyHex string, err error) {
	return SM2GenerateKeyPair()
}

// Encrypt SM2 加密（C1C3C2，hex）。
func (SM2NS) Encrypt(data, publicKeyHex string) (string, error) {
	return SM2Encrypt(data, publicKeyHex)
}

// Decrypt SM2 解密（C1C3C2，hex）。
func (SM2NS) Decrypt(data, privateKeyHex string) (string, error) {
	return SM2Decrypt(data, privateKeyHex)
}

// EncryptC1C2C3 SM2 加密（C1C2C3，hex）。
func (SM2NS) EncryptC1C2C3(data, publicKeyHex string) (string, error) {
	return SM2EncryptC1C2C3(data, publicKeyHex)
}

// DecryptC1C2C3 SM2 解密（C1C2C3，hex）。
func (SM2NS) DecryptC1C2C3(data, privateKeyHex string) (string, error) {
	return SM2DecryptC1C2C3(data, privateKeyHex)
}

// Sign SM2 签名（hex）。
func (SM2NS) Sign(data, privateKeyHex string) (string, error) { return SM2Sign(data, privateKeyHex) }

// Verify SM2 验签（hex）。
func (SM2NS) Verify(data, signatureHex, publicKeyHex string) error {
	return SM2Verify(data, signatureHex, publicKeyHex)
}

// RC4NS RC4 命名空间（已不安全，仅兼容旧协议）。空参数默认：密钥 UTF8，密文 Base64。
type RC4NS struct{}

// Encrypt RC4 加密。keyFmt/outFmt 传空用默认。
func (RC4NS) Encrypt(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return RC4Encrypt(data, key, keyFmt, outFmt)
}

// Decrypt RC4 解密。inFmt/keyFmt 传空用默认。
func (RC4NS) Decrypt(data, key string, inFmt, keyFmt Fmt) (string, error) {
	return RC4Decrypt(data, key, inFmt, keyFmt)
}
