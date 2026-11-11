package dcrypto

// AESNS AES 加解密命名空间（密钥/IV 均为十六进制字符串，明文为普通文本）。
type AESNS struct{}

// EncryptCBC AES-CBC 加密（PKCS7），返回密文十六进制。
func (AESNS) EncryptCBC(data, keyHex, IVhex string) (string, error) {
	return AESEncryptCBC(data, keyHex, IVhex)
}

// DecryptCBC AES-CBC 解密，密文为十六进制。
func (AESNS) DecryptCBC(data, keyHex, IVhex string) (string, error) {
	return AESDecryptCBC(data, keyHex, IVhex)
}

// EncryptECB AES-ECB 加密（PKCS7），返回密文十六进制。
// 警告：ECB 不安全，仅用于兼容旧协议。
func (AESNS) EncryptECB(data, keyHex string) (string, error) {
	return AESEncryptECB(data, keyHex)
}

// DecryptECB AES-ECB 解密，密文为十六进制。
func (AESNS) DecryptECB(data, keyHex string) (string, error) {
	return AESDecryptECB(data, keyHex)
}

// EncryptGCM AES-GCM 加密，返回「密文||tag」十六进制；nonce 另行传入。
func (AESNS) EncryptGCM(data, keyHex, NonceHex string) (string, error) {
	return AESEncryptGCM(data, keyHex, NonceHex)
}

// DecryptGCM AES-GCM 解密，入参为「密文||tag」十六进制。
func (AESNS) DecryptGCM(data, keyHex, NonceHex string) (string, error) {
	return AESDecryptGCM(data, keyHex, NonceHex)
}

// DESNS DES 加解密命名空间。
type DESNS struct{}

// EncryptCBC DES-CBC 加密（PKCS7），返回密文十六进制。
func (DESNS) EncryptCBC(data, keyHex, IVhex string) (string, error) {
	return DESEncryptCBC(data, keyHex, IVhex)
}

// DecryptCBC DES-CBC 解密，密文为十六进制。
func (DESNS) DecryptCBC(data, keyHex, IVhex string) (string, error) {
	return DESDecryptCBC(data, keyHex, IVhex)
}

// EncryptECB DES-ECB 加密（PKCS7），返回密文十六进制。
func (DESNS) EncryptECB(data, keyHex string) (string, error) {
	return DESEncryptECB(data, keyHex)
}

// DecryptECB DES-ECB 解密，密文为十六进制。
func (DESNS) DecryptECB(data, keyHex string) (string, error) {
	return DESDecryptECB(data, keyHex)
}

// DES3NS 3DES 加解密命名空间。
type DES3NS struct{}

// EncryptCBC 3DES-CBC 加密（PKCS7），返回密文十六进制。
func (DES3NS) EncryptCBC(data, keyHex, IVhex string) (string, error) {
	return DES3EncryptCBC(data, keyHex, IVhex)
}

// DecryptCBC 3DES-CBC 解密，密文为十六进制。
func (DES3NS) DecryptCBC(data, keyHex, IVhex string) (string, error) {
	return DES3DecryptCBC(data, keyHex, IVhex)
}

// EncryptECB 3DES-ECB 加密（PKCS7），返回密文十六进制。
func (DES3NS) EncryptECB(data, keyHex string) (string, error) {
	return DES3EncryptECB(data, keyHex)
}

// DecryptECB 3DES-ECB 解密，密文为十六进制。
func (DES3NS) DecryptECB(data, keyHex string) (string, error) {
	return DES3DecryptECB(data, keyHex)
}

// HashNS 摘要算法命名空间（入参为普通文本，返回小写十六进制）。
type HashNS struct{}

// MD5 计算 MD5 摘要。
func (HashNS) MD5(data string) string { return MD5(data) }

// SHA1 计算 SHA1 摘要。
func (HashNS) SHA1(data string) string { return SHA1(data) }

// SHA256 计算 SHA256 摘要。
func (HashNS) SHA256(data string) string { return SHA256(data) }

// SHA512 计算 SHA512 摘要。
func (HashNS) SHA512(data string) string { return SHA512(data) }

// SM3 计算国密 SM3 摘要。
func (HashNS) SM3(data string) string { return SM3(data) }

// HMACNS HMAC 命名空间（返回小写十六进制）。
type HMACNS struct{}

// SHA1 以 key 计算 HMAC-SHA1。
func (HMACNS) SHA1(data, key string) (string, error) {
	return HMACSHA1(data, key)
}

// SHA256 以 key 计算 HMAC-SHA256。
func (HMACNS) SHA256(data, key string) (string, error) {
	return HMACSHA256(data, key)
}

// SHA512 以 key 计算 HMAC-SHA512。
func (HMACNS) SHA512(data, key string) (string, error) {
	return HMACSHA512(data, key)
}

// CRCNS CRC 校验命名空间。
type CRCNS struct{}

// CRC32 计算 CRC32（IEEE）校验值。
func (CRCNS) CRC32(data string) uint32 { return crc32Of(data) }

// CRC64 计算 CRC64（ISO）校验值。
func (CRCNS) CRC64(data string) uint64 { return crc64Of(data) }

// RSANS RSA 加解密与签名命名空间（密钥为 PEM 文本，密文/签名为十六进制）。
type RSANS struct{}

// GenerateKeyPair 生成 PEM 公钥与私钥；bits<=0 时使用 2048。
func (RSANS) GenerateKeyPair(bits int) (publicKeyPEM, privateKeyPEM string, err error) {
	return RSAGenerateKeyPair(bits)
}

// Encrypt 公钥加密（PKCS#1 v1.5），返回密文十六进制；仅为兼容旧协议。
func (RSANS) Encrypt(data, publicKeyPEM string) (string, error) {
	return RSAEncrypt(data, publicKeyPEM)
}

// Decrypt 私钥解密（PKCS#1 v1.5），密文为十六进制。
func (RSANS) Decrypt(data, privateKeyPEM string) (string, error) {
	return RSADecrypt(data, privateKeyPEM)
}

// EncryptOAEP 公钥加密（SHA-256 OAEP），返回密文十六进制；推荐用于新数据。
func (RSANS) EncryptOAEP(data, publicKeyPEM string) (string, error) {
	return RSAEncryptOAEP(data, publicKeyPEM)
}

// DecryptOAEP 私钥解密（SHA-256 OAEP），密文为十六进制。
func (RSANS) DecryptOAEP(data, privateKeyPEM string) (string, error) {
	return RSADecryptOAEP(data, privateKeyPEM)
}

// EncryptNoPadding 公钥加密（RSA_NO_PADDING 裸 RSA），data 为十六进制明文块。
// 长度不足模长时左侧补 0x00；仅用于兼容既有协议，不可用于业务数据加密。
func (RSANS) EncryptNoPadding(data, publicKeyPEM string) (string, error) {
	return RSAEncryptNoPadding(data, publicKeyPEM)
}

// DecryptNoPadding 私钥解密（RSA_NO_PADDING），返回定长十六进制明文块。
func (RSANS) DecryptNoPadding(data, privateKeyPEM string) (string, error) {
	return RSADecryptNoPadding(data, privateKeyPEM)
}

// Sign 私钥签名（SHA256 + PKCS1v15），返回签名十六进制。
func (RSANS) Sign(data, privateKeyPEM string) (string, error) {
	return RSASign(data, privateKeyPEM)
}

// Verify 公钥验签（SHA256 + PKCS1v15）；签名不匹配返回 error。
func (RSANS) Verify(data, signatureHex, publicKeyPEM string) error {
	return RSAVerify(data, signatureHex, publicKeyPEM)
}

// SM4NS 国密 SM4 加解密命名空间（密钥/IV 均为十六进制字符串）。
type SM4NS struct{}

// EncryptCBC SM4-CBC 加密（PKCS7），返回密文十六进制。
func (SM4NS) EncryptCBC(data, keyHex, IVhex string) (string, error) {
	return SM4EncryptCBC(data, keyHex, IVhex)
}

// DecryptCBC SM4-CBC 解密，密文为十六进制。
func (SM4NS) DecryptCBC(data, keyHex, IVhex string) (string, error) {
	return SM4DecryptCBC(data, keyHex, IVhex)
}

// EncryptECB SM4-ECB 加密（PKCS7），返回密文十六进制。
// 警告：ECB 不安全，仅用于兼容旧协议。
func (SM4NS) EncryptECB(data, keyHex string) (string, error) {
	return SM4EncryptECB(data, keyHex)
}

// DecryptECB SM4-ECB 解密，密文为十六进制。
func (SM4NS) DecryptECB(data, keyHex string) (string, error) {
	return SM4DecryptECB(data, keyHex)
}

// EncryptGCM SM4-GCM 加密，返回「密文||tag」十六进制；nonce 另行传入。
func (SM4NS) EncryptGCM(data, keyHex, NonceHex string) (string, error) {
	return SM4EncryptGCM(data, keyHex, NonceHex)
}

// DecryptGCM SM4-GCM 解密，入参为「密文||tag」十六进制。
func (SM4NS) DecryptGCM(data, keyHex, NonceHex string) (string, error) {
	return SM4DecryptGCM(data, keyHex, NonceHex)
}

// SM2NS 国密 SM2 加解密与签名命名空间（密钥、密文、签名均为十六进制）。
type SM2NS struct{}

// GenerateKeyPair 生成 SM2 密钥对：公钥 65 字节（04 开头），私钥 32 字节。
func (SM2NS) GenerateKeyPair() (publicKeyHex, privateKeyHex string, err error) {
	return SM2GenerateKeyPair()
}

// Encrypt 公钥加密（C1C3C2 顺序，国密标准），返回密文十六进制。
func (SM2NS) Encrypt(data, publicKeyHex string) (string, error) {
	return SM2Encrypt(data, publicKeyHex)
}

// Decrypt 私钥解密（C1C3C2 顺序），密文为十六进制。
func (SM2NS) Decrypt(data, privateKeyHex string) (string, error) {
	return SM2Decrypt(data, privateKeyHex)
}

// EncryptC1C2C3 公钥加密（旧版 C1C2C3 顺序），返回密文十六进制。
func (SM2NS) EncryptC1C2C3(data, publicKeyHex string) (string, error) {
	return SM2EncryptC1C2C3(data, publicKeyHex)
}

// DecryptC1C2C3 私钥解密（旧版 C1C2C3 顺序），密文为十六进制。
func (SM2NS) DecryptC1C2C3(data, privateKeyHex string) (string, error) {
	return SM2DecryptC1C2C3(data, privateKeyHex)
}

// Sign 私钥签名（SM3 + SM2，默认 UID），返回 ASN.1 DER 签名的十六进制。
func (SM2NS) Sign(data, privateKeyHex string) (string, error) {
	return SM2Sign(data, privateKeyHex)
}

// Verify 公钥验签；签名不匹配返回 error。
func (SM2NS) Verify(data, signatureHex, publicKeyHex string) error {
	return SM2Verify(data, signatureHex, publicKeyHex)
}

// RC4NS RC4 流密码命名空间（加解密同一操作，key 为十六进制）。
// 警告：RC4 不安全，仅供逆向复现旧协议。
type RC4NS struct{}

// Encrypt 以十六进制 key 加密，返回密文十六进制。
func (RC4NS) Encrypt(data, keyHex string) (string, error) {
	return RC4Encrypt(data, keyHex)
}

// Decrypt 以十六进制 key 解密十六进制密文，返回明文。
func (RC4NS) Decrypt(data, keyHex string) (string, error) {
	return RC4Decrypt(data, keyHex)
}
