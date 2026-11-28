package dresult

import (
	"encoding/json"
	"fmt"
)

// CodeOK 成功约定码；IsOK 与 Code==CodeOK 一致。
const CodeOK = 200

// Result 统一返回信封：既可作 Go 方法返回值，也可 JSON 序列化给接口/前端。
// Code==200 为成功，其它码均为失败；业务码由调用方自定义。
type Result[T any] struct {
	Code int    `json:"code"`           // 业务状态码；200 表示成功
	Msg  string `json:"msg"`            // 人类可读说明文案
	Data T      `json:"data,omitempty"` // 成功或失败时附带的业务数据
	err  error  `json:"-"`              // 仅服务端日志，不序列化
}

func firstErr(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	return errs[0]
}

// OK 构造成功结果，默认文案 "ok"。
func OK[T any](data T) Result[T] {
	return Result[T]{Code: CodeOK, Msg: "ok", Data: data}
}

// OKMsg 构造成功结果，自定义文案；msg 为空时用 "ok"。
func OKMsg[T any](msg string, data T) Result[T] {
	if msg == "" {
		msg = "ok"
	}
	return Result[T]{Code: CodeOK, Msg: msg, Data: data}
}

// Of 完全自定义 code/msg/data；是否成功由 code==CodeOK 决定。
func Of[T any](code int, msg string, data T, err ...error) Result[T] {
	return Result[T]{
		Code: code,
		Msg:  msg,
		Data: data,
		err:  firstErr(err),
	}
}

// Fail 构造失败结果，Data 为零值。code 误传 CodeOK 时改为 1。
func Fail[T any](code int, msg string, err ...error) Result[T] {
	var zero T
	return FailData(code, msg, zero, err...)
}

// FailData 构造失败结果并附带 Data。code 误传 CodeOK 时改为 1。
func FailData[T any](code int, msg string, data T, err ...error) Result[T] {
	if code == CodeOK {
		code = 1
	}
	if msg == "" {
		msg = "fail"
	}
	return Result[T]{
		Code: code,
		Msg:  msg,
		Data: data,
		err:  firstErr(err),
	}
}

// FromErr 将 error 转为结果；err 为 nil 时返回零值成功，否则 Fail(1, err.Error())。
func FromErr[T any](err error) Result[T] {
	if err == nil {
		var zero T
		return OK(zero)
	}
	return Fail[T](1, err.Error(), err)
}

// IsOK 是否成功（Code==200）。
func (r Result[T]) IsOK() bool {
	return r.Code == CodeOK
}

// IsFail 是否失败。
func (r Result[T]) IsFail() bool {
	return r.Code != CodeOK
}

// Get 成功时返回 Data 与 true；失败返回零值与 false。
func (r Result[T]) Get() (T, bool) {
	if r.IsOK() {
		return r.Data, true
	}
	var zero T
	return zero, false
}

// Must 成功返回 Data；失败 panic（仅适合确定成功的路径）。
func (r Result[T]) Must() T {
	if r.IsOK() {
		return r.Data
	}
	panic(fmt.Sprintf("Result fail: code=%d msg=%s", r.Code, r.Msg))
}

// Err 成功返回 nil；失败优先返回内部 err，否则生成带 code/msg 的 error。
func (r Result[T]) Err() error {
	if r.IsOK() {
		return nil
	}
	if r.err != nil {
		return r.err
	}
	if r.Msg == "" {
		return fmt.Errorf("code=%d", r.Code)
	}
	return fmt.Errorf("code=%d msg=%s", r.Code, r.Msg)
}

// JSON 紧凑 JSON 文本；序列化失败返回空串。
func (r Result[T]) JSON() string {
	b, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	return string(b)
}

// PrettyJSON 缩进 JSON 文本；序列化失败返回空串。
func (r Result[T]) PrettyJSON() string {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return ""
	}
	return string(b)
}

// String 实现 fmt.Stringer，等同 JSON()。
func (r Result[T]) String() string {
	return r.JSON()
}
