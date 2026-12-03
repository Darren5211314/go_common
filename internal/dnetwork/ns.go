package dnetwork

// NetworkNS 网络验证命名空间。
type NetworkNS struct{}

// New 按配置创建网络验证客户端。
func (NetworkNS) New(cfg Config) (*Client, error) { return New(cfg) }

// NewFromJSON 从 JSON 配置创建网络验证客户端。
func (NetworkNS) NewFromJSON(raw []byte) (*Client, error) { return NewFromJSON(raw) }
