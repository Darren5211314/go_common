package djs

import (
	"errors"
	"sync"
)

// V8Backend 可选 V8 引擎后端（由 jsv8 子模块实现并注册）。
type V8Backend interface {
	Eval(code string) (string, error)
	SetVar(name string, value any) error
	GetRaw(name string) (any, bool, error)
	Interrupt() bool
	ClearInterrupt()
	Close()
}

// V8Factory 创建 V8 后端；由 jsv8.Register / init 注入。
type V8Factory func() (V8Backend, error)

var (
	v8Mu      sync.RWMutex
	v8Factory V8Factory
)

// RegisterV8 注册 V8 工厂。通常由空白导入 gitee.com/darren8/go-private-modules/jsv8 自动完成。
func RegisterV8(f V8Factory) {
	v8Mu.Lock()
	v8Factory = f
	v8Mu.Unlock()
}

func newV8() (backend, error) {
	v8Mu.RLock()
	f := v8Factory
	v8Mu.RUnlock()
	if f == nil {
		return nil, errors.New("未启用 V8：请依赖并导入 gitee.com/darren8/go-private-modules/jsv8（需 CGO，非 Windows）；或改用 goja")
	}
	impl, err := f()
	if err != nil {
		return nil, err
	}
	if impl == nil {
		return nil, errors.New("V8 工厂返回空后端")
	}
	return &v8Adapter{impl: impl}, nil
}

type v8Adapter struct {
	impl V8Backend
}

func (a *v8Adapter) eval(code string) (string, error) { return a.impl.Eval(code) }
func (a *v8Adapter) setVar(name string, value any) error {
	return a.impl.SetVar(name, value)
}
func (a *v8Adapter) getRaw(name string) (any, bool, error) { return a.impl.GetRaw(name) }
func (a *v8Adapter) interrupt() bool                       { return a.impl.Interrupt() }
func (a *v8Adapter) clearInterrupt()                       { a.impl.ClearInterrupt() }
func (a *v8Adapter) close()                                 { a.impl.Close() }
