//go:build !cgo || windows

package jsv8

import (
	"errors"

	"gitee.com/darren8/go-private-modules/internal/djs"
)

func init() {
	djs.RegisterV8(unsupported)
}

// Register 显式注册（本平台无可用 V8，工厂恒返回错误）。
func Register() {
	djs.RegisterV8(unsupported)
}

func unsupported() (djs.V8Backend, error) {
	return nil, errors.New("当前平台未提供 V8：需 Linux/macOS + CGO_ENABLED=1；Windows 请用 goja")
}
