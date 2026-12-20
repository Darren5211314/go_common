package dip

// IPNS 对外命名空间类型（根包通过类型别名导出）。
type IPNS struct{}

// Valid 判断文本是否为合法 IP 地址（IPv4 或 IPv6）。
func (IPNS) Valid(text string) bool {
	return isValidIP(text)
}

// Version 返回 "IPv4" / "IPv6"；非法地址返回空串。
func (IPNS) Version(text string) string {
	return ipVersion(text)
}

// IsPrivate 判断是否为私有地址（含 IPv6 ULA）。
func (IPNS) IsPrivate(text string) bool {
	return isPrivate(text)
}

// IsLoopback 判断是否为回环地址（127.0.0.0/8、::1）。
func (IPNS) IsLoopback(text string) bool {
	return isLoopback(text)
}

// Random 生成公网风格的随机 IPv4 地址。
func (IPNS) Random() string {
	return randomIP()
}

// Local 返回本机首个非回环、非 link-local 的 IPv4；取不到返回空串。
func (IPNS) Local() string {
	return localIP()
}

// Public 按接口编号单源取公网 IP；未知编号或失败返回 error。
func (IPNS) Public(iface int) (string, error) {
	return publicIP(iface)
}

// PublicFirst 按序尝试多个源取公网 IP；参数为空用默认顺序 14→7→2→1→4。
func (IPNS) PublicFirst(ifaces ...int) (string, error) {
	return publicIPFirst(ifaces...)
}

// LoadDB 加载 ip2region xdb 文件，供 Get 使用。
func (IPNS) LoadDB(path string) error {
	return loadXDB(path)
}

// LoadDefaultDB 加载 data/ip2region_v4.xdb（工作目录或可执行文件旁）。
func (IPNS) LoadDefaultDB() error {
	return loadDefaultXDB()
}

// Get 查询 IP 归属地；未加载 IP 库返回 ErrNotLoaded。
func (IPNS) Get(ipText string) (string, error) {
	return query(ipText)
}
