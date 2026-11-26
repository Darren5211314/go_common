package dcodec

// CodecNS 编码/解码命名空间。
type CodecNS struct{}

// URLEncode 对 query 组件做 URL 编码（空格编码为 %20）。
func (CodecNS) URLEncode(text string) string { return urlEncode(text) }

// URLDecode 对 URL 编码文本解码；失败返回空串。
func (CodecNS) URLDecode(text string) string { return urlDecode(text) }

// GetParam 取 URL 查询参数；找不到或非法返回空串。
func (CodecNS) GetParam(rawURL, key string) string {
	return queryParam(rawURL, key)
}

// NewQuery 创建查询参数构建器；用 SetDefault 写入（空串/整数<=0 视为空）。
func (CodecNS) NewQuery() *Query {
	return NewQuery()
}

// Base64Encode 使用标准 Base64 编码。
func (CodecNS) Base64Encode(text string) string { return base64Encode(text) }

// Base64Decode 使用标准 Base64 解码；失败返回空串。
func (CodecNS) Base64Decode(text string) string { return base64Decode(text) }

// Base64URLEncode 使用 URL 安全无填充 Base64 编码。
func (CodecNS) Base64URLEncode(text string) string {
	return base64URLEncode(text)
}

// Base64URLDecode 使用 URL 安全无填充 Base64 解码；失败返回空串。
func (CodecNS) Base64URLDecode(text string) string {
	return base64URLDecode(text)
}

// HexEncode 转为小写十六进制文本。
func (CodecNS) HexEncode(text string) string { return hexEncode(text) }

// HexDecode 十六进制文本还原为原始字节串；失败返回空串。
func (CodecNS) HexDecode(text string) string { return hexDecode(text) }

// IsUTF8 判断字节串是否为合法 UTF-8。
func (CodecNS) IsUTF8(text string) bool { return isUTF8(text) }

// ToGBK 把 UTF-8 文本转为 GBK 字节；含无法表示字符时返回 error。
func (CodecNS) ToGBK(text string) ([]byte, error) {
	return toGBK(text)
}

// FromGBK 把 GBK 字节转为 UTF-8 文本；非法字节返回 error。
func (CodecNS) FromGBK(data []byte) (string, error) {
	return fromGBK(data)
}

// DetectCharset 推断字节串字符集（BOM → Content-Type → HTML meta → UTF-8 → gb18030）。
func (CodecNS) DetectCharset(contentType string, data []byte) string {
	return DetectCharset(contentType, data)
}

// ToUTF8 把指定字符集的字节串转为 UTF-8 文本。
func (CodecNS) ToUTF8(data []byte, charset string) (string, error) {
	return ToUTF8(data, charset)
}

// AutoToUTF8 自动探测字符集并转为 UTF-8，返回文本与探测到的字符集名。
func (CodecNS) AutoToUTF8(contentType string, data []byte) (string, string, error) {
	return AutoToUTF8(contentType, data)
}

// Convert 在任意两种字符集之间转换（支持 gbk/big5/shift_jis/windows-1252 等）。
func (CodecNS) Convert(data []byte, fromCharset, toCharset string) ([]byte, error) {
	return Convert(data, fromCharset, toCharset)
}
