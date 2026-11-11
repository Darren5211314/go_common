//go:build !cgo || windows || !v8

package djs

import "errors"

func newV8() (backend, error) {
	return nil, errors.New("当前构建未启用 V8：需 CGO_ENABLED=1 且 -tags v8（Windows 无 v8go 预编译库，请改用 goja）")
}
