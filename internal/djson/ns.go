package djson

// JSONNS 对外命名空间类型（根包通过类型别名导出）。
// 路径用点号分隔，数组下标为数字段，例如 data.tags.0。
type JSONNS struct{}

// Valid 判断文本是否为合法 JSON。
func (JSONNS) Valid(text string) bool {
	return isValidJSON(text)
}

// Parse 解析文本为可复用文档，重复读写时避免多次解析。
func (JSONNS) Parse(text string) (*Document, error) {
	return Parse(text)
}

// NewDocument 创建空对象文档。
func (JSONNS) NewDocument() *Document {
	return NewDocument()
}

// Has 判断 path 是否存在。
func (JSONNS) Has(text, path string) bool {
	return existsAt(text, path)
}

// Count 返回 path 处对象成员数或数组长度；不存在返回 0。
func (JSONNS) Count(text, path string) int {
	return memberCount(text, path)
}

// GetString 取字符串值；不存在或类型不符返回空串。
func (JSONNS) GetString(text, path string) string {
	return getText(text, path)
}

// GetInt 取整数值；不存在或类型不符返回 0。
func (JSONNS) GetInt(text, path string) int64 {
	return getInt(text, path)
}

// GetFloat 取浮点值；不存在或类型不符返回 0。
func (JSONNS) GetFloat(text, path string) float64 {
	return getFloat(text, path)
}

// GetBool 取布尔值；不存在或类型不符返回 false。
func (JSONNS) GetBool(text, path string) bool {
	return getBool(text, path)
}

// GetJSON 取子节点并序列化为 JSON 文本；不存在返回空串。
func (JSONNS) GetJSON(text, path string) string {
	return getJSON(text, path)
}

// SetString 写入字符串值，返回新 JSON 文本；中间节点自动创建。
func (JSONNS) SetString(text, path, value string) (string, error) {
	return setText(text, path, value)
}

// SetInt 写入整数值，返回新 JSON 文本；中间节点自动创建。
func (JSONNS) SetInt(text, path string, value int64) (string, error) {
	return setInt(text, path, value)
}

// SetFloat 写入浮点值，返回新 JSON 文本；中间节点自动创建。
func (JSONNS) SetFloat(text, path string, value float64) (string, error) {
	return setFloat(text, path, value)
}

// SetBool 写入布尔值，返回新 JSON 文本；中间节点自动创建。
func (JSONNS) SetBool(text, path string, value bool) (string, error) {
	return setBool(text, path, value)
}

// SetJSON 写入 JSON 片段（对象/数组/标量文本），返回新 JSON 文本。
func (JSONNS) SetJSON(text, path, jsonFrag string) (string, error) {
	return setJSON(text, path, jsonFrag)
}

// Compact 去除多余空白；非法 JSON 返回空串。
func (JSONNS) Compact(text string) string {
	return compact(text)
}

// Pretty 以两空格缩进美化；非法 JSON 返回空串。
func (JSONNS) Pretty(text string) string {
	return pretty(text)
}
