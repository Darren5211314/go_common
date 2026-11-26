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
