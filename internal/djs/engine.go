// Package djs 嵌入式 JS 引擎：默认 goja（免 CGO），可选 V8（需导入 jsv8 子模块）。
package djs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	// ErrClosed 引擎已关闭。
	ErrClosed = errors.New("引擎已关闭")
	// ErrEmptyCode 代码为空。
	ErrEmptyCode = errors.New("代码为空")
	// ErrEmptyVarName 变量名为空。
	ErrEmptyVarName = errors.New("变量名为空")
	// ErrVarNotFound 变量不存在。
	ErrVarNotFound = errors.New("变量不存在")
	// ErrTypeMismatch 变量类型不符。
	ErrTypeMismatch = errors.New("变量类型不符")
	// ErrUnsupportedEngine 不支持的引擎。
	ErrUnsupportedEngine = errors.New("不支持的引擎")
	// ErrEmptyPath 文件路径为空。
	ErrEmptyPath = errors.New("路径为空")
)

// 后端 具体 JS 实现。
type backend interface {
	eval(code string) (string, error)
	setVar(name string, value any) error
	getRaw(name string) (any, bool, error)
	// interrupt 中断当前执行；返回 true 表示中断后该后端不可再复用。
	interrupt() bool
	// clearInterrupt 清除可能残留的中断标记，保证引擎可安全复用。
	clearInterrupt()
	close()
}

type backendBox struct {
	impl backend
}

// Engine 有状态 JS 引擎（内部加锁，多 goroutine 共用会串行，不崩溃）。
type Engine struct {
	mu     sync.Mutex
	box    atomic.Pointer[backendBox]
	closed bool
	name   string
}

// 新建引擎 按名称创建后端；空或 goja 用 goja；v8 需已 RegisterV8（通常空白导入 jsv8）。
func newEngine(engineName string) (*Engine, error) {
	name := strings.ToLower(strings.TrimSpace(engineName))
	if name == "" {
		name = "goja"
	}
	var (
		backendInst backend
		err         error
	)
	switch name {
	case "goja":
		backendInst, err = newGoja()
	case "v8":
		backendInst, err = newV8()
	default:
		return nil, fmt.Errorf("%w: %s（支持 goja / v8）", ErrUnsupportedEngine, engineName)
	}
	if err != nil {
		return nil, err
	}
	engine := &Engine{name: name}
	engine.box.Store(&backendBox{impl: backendInst})
	return engine, nil
}

// Close 释放引擎资源。
func (e *Engine) Close() {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return
	}
	e.closed = true
	if box := e.box.Swap(nil); box != nil {
		box.impl.close()
	}
}

// Name 返回 goja 或 v8。
func (e *Engine) Name() string {
	if e == nil {
		return ""
	}
	return e.name
}

func (e *Engine) loadBackend() (backend, error) {
	box := e.box.Load()
	if box == nil {
		return nil, ErrClosed
	}
	return box.impl, nil
}

// Eval 执行代码，返回最后表达式的字符串形式。
func (e *Engine) Eval(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", ErrEmptyCode
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return "", ErrClosed
	}
	impl, err := e.loadBackend()
	if err != nil {
		return "", err
	}
	return impl.eval(code)
}

// EvalContext 执行代码并支持 ctx 取消（取消会中断脚本执行）。
// 对 goja 中断后引擎仍可复用；对 v8 中断后引擎会被关闭。
func (e *Engine) EvalContext(ctx context.Context, code string) (string, error) {
	if ctx == nil {
		return e.Eval(code)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", ErrEmptyCode
	}

	impl, err := e.loadBackend()
	if err != nil {
		return "", err
	}

	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return "", ErrClosed
	}

	stopWatch := make(chan struct{})
	watchDone := make(chan struct{})
	var permanent atomic.Bool
	go func() {
		defer close(watchDone)
		select {
		case <-ctx.Done():
			permanent.Store(impl.interrupt())
		case <-stopWatch:
		}
	}()

	result, evalErr := impl.eval(code)

	close(stopWatch)
	<-watchDone // 确保不再有 goroutine 触碰后端，再释放锁供 Close 使用
	// 若中断发生在脚本已结束之后，goja 会把它留给下一次执行；这里统一清除。
	impl.clearInterrupt()
	e.mu.Unlock()

	// 脚本已成功算出结果时，即使此时 ctx 刚好取消也不丢结果。
	if evalErr == nil {
		if permanent.Load() {
			e.Close()
		}
		return result, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		if permanent.Load() {
			e.Close()
		}
		return "", ctxErr
	}
	return "", evalErr
}

// EvalFile 读取文件并执行。
func (e *Engine) EvalFile(path string) (string, error) {
	data, err := readScript(path)
	if err != nil {
		return "", err
	}
	return e.Eval(string(data))
}

// EvalFileContext 读取文件并执行，支持 ctx 取消。
func (e *Engine) EvalFileContext(ctx context.Context, path string) (string, error) {
	data, err := readScript(path)
	if err != nil {
		return "", err
	}
	return e.EvalContext(ctx, string(data))
}

func readScript(path string) ([]byte, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, ErrEmptyPath
	}
	return os.ReadFile(path)
}

// SetVar 设置全局变量。
func (e *Engine) SetVar(name string, value any) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrEmptyVarName
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrClosed
	}
	impl, err := e.loadBackend()
	if err != nil {
		return err
	}
	return impl.setVar(name, normalizeValue(value))
}

func (e *Engine) getRawLocked(name string) (any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyVarName
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrClosed
	}
	impl, err := e.loadBackend()
	if err != nil {
		return nil, err
	}
	value, exists, err := impl.getRaw(name)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrVarNotFound
	}
	return value, nil
}

// GetString 读取全局变量为字符串。
func (e *Engine) GetString(name string) (string, error) {
	value, err := e.getRawLocked(name)
	if err != nil {
		return "", err
	}
	switch v := value.(type) {
	case string:
		return v, nil
	case fmt.Stringer:
		return v.String(), nil
	default:
		return fmt.Sprint(v), nil
	}
}

// GetInt 读取全局变量为 int64。
func (e *Engine) GetInt(name string) (int64, error) {
	value, err := e.getRawLocked(name)
	if err != nil {
		return 0, err
	}
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case float32:
		return int64(v), nil
	default:
		return 0, ErrTypeMismatch
	}
}

// GetFloat 读取全局变量为 float64。
func (e *Engine) GetFloat(name string) (float64, error) {
	value, err := e.getRawLocked(name)
	if err != nil {
		return 0, err
	}
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case int:
		return float64(v), nil
	default:
		return 0, ErrTypeMismatch
	}
}

// GetBool 读取全局变量为 bool。
func (e *Engine) GetBool(name string) (bool, error) {
	value, err := e.getRawLocked(name)
	if err != nil {
		return false, err
	}
	b, ok := value.(bool)
	if !ok {
		return false, ErrTypeMismatch
	}
	return b, nil
}

func normalizeValue(value any) any {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string, bool, int64, float64:
		return v
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case float32:
		return float64(v)
	default:
		return fmt.Sprint(v)
	}
}
