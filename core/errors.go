package core

import (
	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dlog"
	"gitee.com/darren8/go-private-modules/internal/dproxy"
	"gitee.com/darren8/go-private-modules/internal/dthread"
)

// 导出各模块的错误值，便于调用方用 errors.Is 精确判断。
var (
	// 文件
	ErrEmptyPath = dfile.ErrEmptyPath

	// HTTP
	ErrEmptyURL = dhttp.ErrEmptyURL

	// 线程池
	ErrThreadNotStarted = dthread.ErrNotStarted
	ErrThreadStopped    = dthread.ErrStopped
	ErrNilTask          = dthread.ErrNilTask
	ErrWaitTimeout      = dthread.ErrWaitTimeout
	ErrTaskCanceled     = dthread.ErrTaskCanceled

	// 代理池
	ErrProxyNotStarted = dproxy.ErrNotStarted
	ErrProxyClosed     = dproxy.ErrClosed
	ErrProxyGetTimeout = dproxy.ErrGetTimeout
	ErrProxyNoLink     = dproxy.ErrNoLink
)

// LogConfig 日志配置（控制台/文件/级别/轮转）。
type LogConfig = dlog.Config

// ConfigureLog 应用日志配置；失败时保持原配置不变。
func ConfigureLog(cfg LogConfig) error {
	return dlog.Configure(cfg)
}

// SetLogLevel 动态调整日志级别（debug/info/warn/error）。
func SetLogLevel(level string) error {
	return dlog.SetLevel(level)
}

// SetLogFile 开启日志文件落盘；path 为空则关闭文件输出。
func SetLogFile(path string) error {
	return dlog.SetFile(path)
}

// SyncLog 刷新日志缓冲到输出目标。
func SyncLog() error {
	return dlog.Sync()
}
