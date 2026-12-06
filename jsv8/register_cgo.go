//go:build cgo && !windows

package jsv8

import "gitee.com/darren8/go-private-modules/internal/djs"

func init() {
	djs.RegisterV8(newBackend)
}

// Register 显式注册 V8 工厂（空白导入本包时 init 已注册，一般无需再调）。
func Register() {
	djs.RegisterV8(newBackend)
}
