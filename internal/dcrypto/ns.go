package dcrypto

// AESNS AES 加解密命名空间。
// 短方法默认：密钥/IV=UTF8，密文=Base64，填充=PKCS7（对齐 CryptoJS）。
type AESNS struct{}

func (AESNS) EncryptCBC(data, key, iv string) (string, error) {
	return AESEncryptCBC(data, key, iv)
}
func (AESNS) DecryptCBC(data, key, iv string) (string, error) {
	return AESDecryptCBC(data, key, iv)
}
func (AESNS) EncryptCBCFull(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return AESEncryptCBCFull(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}
func (AESNS) DecryptCBCFull(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return AESDecryptCBCFull(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}
func (AESNS) EncryptECB(data, key string) (string, error) { return AESEncryptECB(data, key) }
func (AESNS) DecryptECB(data, key string) (string, error) { return AESDecryptECB(data, key) }
func (AESNS) EncryptECBFull(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return AESEncryptECBFull(data, key, keyFmt, outFmt, pad)
}
func (AESNS) DecryptECBFull(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return AESDecryptECBFull(data, key, inFmt, keyFmt, pad)
}
func (AESNS) EncryptGCM(data, key, nonce string) (string, error) {
	return AESEncryptGCM(data, key, nonce)
}
func (AESNS) DecryptGCM(data, key, nonce string) (string, error) {
	return AESDecryptGCM(data, key, nonce)
}
func (AESNS) EncryptGCMFull(data, key, nonce string, keyFmt, nonceFmt, outFmt Fmt) (string, error) {
	return AESEncryptGCMFull(data, key, nonce, keyFmt, nonceFmt, outFmt)
}
func (AESNS) DecryptGCMFull(data, key, nonce string, inFmt, keyFmt, nonceFmt Fmt) (string, error) {
	return AESDecryptGCMFull(data, key, nonce, inFmt, keyFmt, nonceFmt)
}

// DESNS DES 加解密命名空间。
type DESNS struct{}

func (DESNS) EncryptCBC(data, key, iv string) (string, error) { return DESEncryptCBC(data, key, iv) }
func (DESNS) DecryptCBC(data, key, iv string) (string, error) { return DESDecryptCBC(data, key, iv) }
func (DESNS) EncryptCBCFull(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return DESEncryptCBCFull(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}
func (DESNS) DecryptCBCFull(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return DESDecryptCBCFull(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}
func (DESNS) EncryptECB(data, key string) (string, error) { return DESEncryptECB(data, key) }
func (DESNS) DecryptECB(data, key string) (string, error) { return DESDecryptECB(data, key) }
func (DESNS) EncryptECBFull(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return DESEncryptECBFull(data, key, keyFmt, outFmt, pad)
}
func (DESNS) DecryptECBFull(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return DESDecryptECBFull(data, key, inFmt, keyFmt, pad)
}

// DES3NS 3DES 加解密命名空间。
type DES3NS struct{}

func (DES3NS) EncryptCBC(data, key, iv string) (string, error) {
	return DES3EncryptCBC(data, key, iv)
}
func (DES3NS) DecryptCBC(data, key, iv string) (string, error) {
	return DES3DecryptCBC(data, key, iv)
}
func (DES3NS) EncryptCBCFull(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return DES3EncryptCBCFull(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}
func (DES3NS) DecryptCBCFull(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return DES3DecryptCBCFull(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}
func (DES3NS) EncryptECB(data, key string) (string, error) { return DES3EncryptECB(data, key) }
func (DES3NS) DecryptECB(data, key string) (string, error) { return DES3DecryptECB(data, key) }
func (DES3NS) EncryptECBFull(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return DES3EncryptECBFull(data, key, keyFmt, outFmt, pad)
}
func (DES3NS) DecryptECBFull(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return DES3DecryptECBFull(data, key, inFmt, keyFmt, pad)
}

// HashNS 摘要算法命名空间（默认小写 hex）。
type HashNS struct{}

func (HashNS) MD5(data string) string        { return MD5(data) }
func (HashNS) MD5Upper(data string) string   { return MD5Upper(data) }
func (HashNS) MD5Base64(data string) string  { return MD5Base64(data) }
func (HashNS) SHA1(data string) string       { return SHA1(data) }
func (HashNS) SHA1Upper(data string) string  { return SHA1Upper(data) }
func (HashNS) SHA1Base64(data string) string { return SHA1Base64(data) }
func (HashNS) SHA256(data string) string     { return SHA256(data) }
func (HashNS) SHA256Upper(data string) string {
	return SHA256Upper(data)
}
func (HashNS) SHA256Base64(data string) string { return SHA256Base64(data) }
func (HashNS) SHA512(data string) string       { return SHA512(data) }
func (HashNS) SHA512Upper(data string) string  { return SHA512Upper(data) }
func (HashNS) SHA512Base64(data string) string { return SHA512Base64(data) }
func (HashNS) SM3(data string) string          { return SM3(data) }
func (HashNS) SM3Upper(data string) string     { return SM3Upper(data) }
func (HashNS) SM3Base64(data string) string    { return SM3Base64(data) }

// HMACNS HMAC 命名空间（默认 UTF-8 密钥，小写 hex 输出）。
type HMACNS struct{}

func (HMACNS) SHA1(data, key string) (string, error)   { return HMACSHA1(data, key) }
func (HMACNS) SHA256(data, key string) (string, error) { return HMACSHA256(data, key) }
func (HMACNS) SHA512(data, key string) (string, error) { return HMACSHA512(data, key) }
func (HMACNS) SHA1Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA1Full(data, key, keyFmt, outFmt)
}
func (HMACNS) SHA256Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA256Full(data, key, keyFmt, outFmt)
}
func (HMACNS) SHA512Full(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return HMACSHA512Full(data, key, keyFmt, outFmt)
}

// CRCNS CRC 校验命名空间。
type CRCNS struct{}

func (CRCNS) CRC32(data string) uint32 { return crc32Of(data) }
func (CRCNS) CRC64(data string) uint64 { return crc64Of(data) }

// RSANS RSA 命名空间（默认密文/签名 Base64；密钥支持 PEM 或裸 SPKI/PKCS8 Base64）。
type RSANS struct{}

func (RSANS) GenerateKeyPair(bits int) (publicKeyPEM, privateKeyPEM string, err error) {
	return RSAGenerateKeyPair(bits)
}
func (RSANS) NormalizeKey(key string) string { return RSANormalizeKey(key) }
func (RSANS) Encrypt(data, publicKey string) (string, error) {
	return RSAEncrypt(data, publicKey)
}
func (RSANS) Decrypt(data, privateKey string) (string, error) {
	return RSADecrypt(data, privateKey)
}
func (RSANS) EncryptFull(data, publicKey string, outFmt Fmt) (string, error) {
	return RSAEncryptFull(data, publicKey, outFmt)
}
func (RSANS) DecryptFull(data, privateKey string, inFmt Fmt) (string, error) {
	return RSADecryptFull(data, privateKey, inFmt)
}
func (RSANS) EncryptOAEP(data, publicKey string) (string, error) {
	return RSAEncryptOAEP(data, publicKey)
}
func (RSANS) DecryptOAEP(data, privateKey string) (string, error) {
	return RSADecryptOAEP(data, privateKey)
}
func (RSANS) EncryptOAEPFull(data, publicKey string, outFmt Fmt) (string, error) {
	return RSAEncryptOAEPFull(data, publicKey, outFmt)
}
func (RSANS) DecryptOAEPFull(data, privateKey string, inFmt Fmt) (string, error) {
	return RSADecryptOAEPFull(data, privateKey, inFmt)
}
func (RSANS) EncryptNoPadding(data, publicKey string) (string, error) {
	return RSAEncryptNoPadding(data, publicKey)
}
func (RSANS) DecryptNoPadding(data, privateKey string) (string, error) {
	return RSADecryptNoPadding(data, privateKey)
}
func (RSANS) Sign(data, privateKey string) (string, error) { return RSASign(data, privateKey) }
func (RSANS) Verify(data, signature, publicKey string) error {
	return RSAVerify(data, signature, publicKey)
}
func (RSANS) SignFull(data, privateKey string, outFmt Fmt) (string, error) {
	return RSASignFull(data, privateKey, outFmt)
}
func (RSANS) VerifyFull(data, signature, publicKey string, sigFmt Fmt) error {
	return RSAVerifyFull(data, signature, publicKey, sigFmt)
}

// SM4NS 国密 SM4 命名空间。
type SM4NS struct{}

func (SM4NS) EncryptCBC(data, key, iv string) (string, error) { return SM4EncryptCBC(data, key, iv) }
func (SM4NS) DecryptCBC(data, key, iv string) (string, error) { return SM4DecryptCBC(data, key, iv) }
func (SM4NS) EncryptCBCFull(data, key, iv string, keyFmt, ivFmt, outFmt Fmt, pad Padding) (string, error) {
	return SM4EncryptCBCFull(data, key, iv, keyFmt, ivFmt, outFmt, pad)
}
func (SM4NS) DecryptCBCFull(data, key, iv string, inFmt, keyFmt, ivFmt Fmt, pad Padding) (string, error) {
	return SM4DecryptCBCFull(data, key, iv, inFmt, keyFmt, ivFmt, pad)
}
func (SM4NS) EncryptECB(data, key string) (string, error) { return SM4EncryptECB(data, key) }
func (SM4NS) DecryptECB(data, key string) (string, error) { return SM4DecryptECB(data, key) }
func (SM4NS) EncryptECBFull(data, key string, keyFmt, outFmt Fmt, pad Padding) (string, error) {
	return SM4EncryptECBFull(data, key, keyFmt, outFmt, pad)
}
func (SM4NS) DecryptECBFull(data, key string, inFmt, keyFmt Fmt, pad Padding) (string, error) {
	return SM4DecryptECBFull(data, key, inFmt, keyFmt, pad)
}
func (SM4NS) EncryptGCM(data, key, nonce string) (string, error) {
	return SM4EncryptGCM(data, key, nonce)
}
func (SM4NS) DecryptGCM(data, key, nonce string) (string, error) {
	return SM4DecryptGCM(data, key, nonce)
}
func (SM4NS) EncryptGCMFull(data, key, nonce string, keyFmt, nonceFmt, outFmt Fmt) (string, error) {
	return SM4EncryptGCMFull(data, key, nonce, keyFmt, nonceFmt, outFmt)
}
func (SM4NS) DecryptGCMFull(data, key, nonce string, inFmt, keyFmt, nonceFmt Fmt) (string, error) {
	return SM4DecryptGCMFull(data, key, nonce, inFmt, keyFmt, nonceFmt)
}

// SM2NS 国密 SM2（密钥/密文/签名仍为十六进制，与国密工具链一致）。
type SM2NS struct{}

func (SM2NS) GenerateKeyPair() (publicKeyHex, privateKeyHex string, err error) {
	return SM2GenerateKeyPair()
}
func (SM2NS) Encrypt(data, publicKeyHex string) (string, error) {
	return SM2Encrypt(data, publicKeyHex)
}
func (SM2NS) Decrypt(data, privateKeyHex string) (string, error) {
	return SM2Decrypt(data, privateKeyHex)
}
func (SM2NS) EncryptC1C2C3(data, publicKeyHex string) (string, error) {
	return SM2EncryptC1C2C3(data, publicKeyHex)
}
func (SM2NS) DecryptC1C2C3(data, privateKeyHex string) (string, error) {
	return SM2DecryptC1C2C3(data, privateKeyHex)
}
func (SM2NS) Sign(data, privateKeyHex string) (string, error) { return SM2Sign(data, privateKeyHex) }
func (SM2NS) Verify(data, signatureHex, publicKeyHex string) error {
	return SM2Verify(data, signatureHex, publicKeyHex)
}

// RC4NS RC4 命名空间（默认 UTF-8 密钥，Base64 密文）。
type RC4NS struct{}

func (RC4NS) Encrypt(data, key string) (string, error) { return RC4Encrypt(data, key) }
func (RC4NS) Decrypt(data, key string) (string, error) { return RC4Decrypt(data, key) }
func (RC4NS) EncryptFull(data, key string, keyFmt, outFmt Fmt) (string, error) {
	return RC4EncryptFull(data, key, keyFmt, outFmt)
}
func (RC4NS) DecryptFull(data, key string, inFmt, keyFmt Fmt) (string, error) {
	return RC4DecryptFull(data, key, inFmt, keyFmt)
}
