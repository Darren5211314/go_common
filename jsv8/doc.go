// Package jsv8 为 darren JS 提供可选 V8 后端（依赖 rogchap.com/v8go）。
//
// 根模块默认不含 v8go。需要 V8 时：
//
//	import _ "gitee.com/darren8/go-private-modules/jsv8"
//	engine, err := darren.JS.Create("v8")
//
// 要求：非 Windows、CGO_ENABLED=1。Windows 请使用 goja。
package jsv8
