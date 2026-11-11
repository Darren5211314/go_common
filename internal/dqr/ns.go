package dqr

// QRNS 对外命名空间类型（根包通过类型别名导出）。
// 纠错级别固定 Medium；size<=0 时默认边长 256。
type QRNS struct{}

// Generate 生成二维码 PNG，返回 Base64 文本（不含 data: 前缀）。
func (QRNS) Generate(content string, size int) (string, error) {
	return generate(content, size)
}

// GenerateFile 生成二维码 PNG 并写入 path，父目录自动创建。
func (QRNS) GenerateFile(content, path string, size int) error {
	return genToFile(content, path, size)
}

// ParseFile 解析 PNG 图片文件中的二维码，返回其文本内容。
func (QRNS) ParseFile(path string) (string, error) {
	return parseFile(path)
}

// ParseBase64 解析 Base64 编码的 PNG 二维码，返回其文本内容。
func (QRNS) ParseBase64(pngBase64 string) (string, error) {
	return parseBase64(pngBase64)
}
