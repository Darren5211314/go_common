package djson

// Document 持有一次解析结果，重复读写同一 JSON 时避免反复解析。
// 零值不可用，请用 Parse 或 NewDocument 创建。
type Document struct {
	root any
}

// Parse 解析文本为可复用文档；非法 JSON 返回 ErrInvalidJSON。
func Parse(text string) (*Document, error) {
	root, err := parse(text)
	if err != nil {
		return nil, ErrInvalidJSON
	}
	return &Document{root: root}, nil
}

// NewDocument 创建空对象文档，便于从零构建。
func NewDocument() *Document {
	return &Document{root: map[string]any{}}
}

// Root 返回底层已解析数据的只读视图（调用方不应修改）。
func (d *Document) Root() any {
	if d == nil {
		return nil
	}
	return d.root
}

// Has 判断路径是否存在。
func (d *Document) Has(path string) bool {
	if d == nil {
		return false
	}
	_, exists := load(d.root, path)
	return exists
}

// Count 返回对象字段数或数组长度；路径空则对根取值。
func (d *Document) Count(path string) int {
	if d == nil {
		return 0
	}
	value, exists := load(d.root, path)
	if !exists {
		return 0
	}
	return countValue(value)
}

// Value 返回路径对应的原始值。
func (d *Document) Value(path string) (any, bool) {
	if d == nil {
		return nil, false
	}
	return load(d.root, path)
}

// GetString 取路径对应值并转为文本；找不到返回空串。
func (d *Document) GetString(path string) string {
	value, exists := d.Value(path)
	if !exists {
		return ""
	}
	return valueText(value)
}

// GetInt 取路径对应整数；找不到或非数字返回 0。
func (d *Document) GetInt(path string) int64 {
	value, exists := d.Value(path)
	if !exists {
		return 0
	}
	return valueInt(value)
}

// GetFloat 取路径对应浮点数；找不到或非数字返回 0。
func (d *Document) GetFloat(path string) float64 {
	value, exists := d.Value(path)
	if !exists {
		return 0
	}
	return valueFloat(value)
}

// GetBool 取路径对应布尔；找不到返回 false。
func (d *Document) GetBool(path string) bool {
	value, exists := d.Value(path)
	if !exists {
		return false
	}
	return valueBool(value)
}

// GetJSON 取路径对应子树的紧凑 JSON；找不到返回空串。
func (d *Document) GetJSON(path string) string {
	value, exists := d.Value(path)
	if !exists {
		return ""
	}
	encode, err := compactEncode(value)
	if err != nil {
		return ""
	}
	return encode
}

func (d *Document) set(path string, value any) error {
	if d == nil {
		return ErrInvalidJSON
	}
	newRoot, err := store(d.root, path, value)
	if err != nil {
		return err
	}
	d.root = newRoot
	return nil
}

// SetString 设置路径为字符串。
func (d *Document) SetString(path, value string) error {
	return d.set(path, value)
}

// SetInt 设置路径为整数。
func (d *Document) SetInt(path string, value int64) error {
	return d.set(path, value)
}

// SetFloat 设置路径为小数。
func (d *Document) SetFloat(path string, value float64) error {
	return d.set(path, value)
}

// SetBool 设置路径为布尔。
func (d *Document) SetBool(path string, value bool) error {
	return d.set(path, value)
}

// SetJSON 设置路径为 JSON 片段（须可解析）。
func (d *Document) SetJSON(path, jsonFrag string) error {
	value, err := parse(jsonFrag)
	if err != nil {
		return ErrInvalidJSON
	}
	return d.set(path, value)
}

// JSON 返回紧凑 JSON 文本。
func (d *Document) JSON() string {
	if d == nil {
		return ""
	}
	encode, err := compactEncode(d.root)
	if err != nil {
		return ""
	}
	return encode
}

// Pretty 返回缩进 2 空格的 JSON 文本。
func (d *Document) Pretty() string {
	return pretty(d.JSON())
}
