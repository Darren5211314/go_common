package djs

// JSNS JS 引擎工厂命名空间。
type JSNS struct{}

// Create 创建有状态引擎；空或 goja 用 goja；v8 需已导入 jsv8 子模块并满足 CGO/平台要求。
func (JSNS) Create(engineName string) (*Engine, error) {
	return newEngine(engineName)
}
