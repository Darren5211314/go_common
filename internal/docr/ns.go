package docr

// OCRNS 打码平台命名空间；平台以字段并列扩展（TT / 后续 XX）。
type OCRNS struct {
	TT TTNS
}

// TTNS 套套（ttocr）平台入口。
type TTNS struct{}

// New 按配置创建套套客户端。
func (TTNS) New(cfg TTConfig) (*TTClient, error) {
	return NewTT(cfg)
}
