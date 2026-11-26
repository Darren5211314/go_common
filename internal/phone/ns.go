package phone

// PhoneNS 接码平台命名空间。
type PhoneNS struct{}

// New 按配置创建接码客户端；不自动登录。
func (PhoneNS) New(cfg Config) (*Client, error) {
	return New(cfg)
}
