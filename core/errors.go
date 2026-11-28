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
	// ErrEmptyPath 文件路径为空。
	ErrEmptyPath = dfile.ErrEmptyPath

	// ErrEmptyURL 请求 URL 为空。
	ErrEmptyURL = dhttp.ErrEmptyURL

	// ErrThreadNotStarted 线程池尚未启动。
	ErrThreadNotStarted = dthread.ErrNotStarted
	// ErrThreadStopped 线程池已停止。
	ErrThreadStopped = dthread.ErrStopped
	// ErrNilTask 任务句柄为空。
	ErrNilTask = dthread.ErrNilTask
	// ErrWaitTimeout 等待任务结果超时。
	ErrWaitTimeout = dthread.ErrWaitTimeout
	// ErrTaskCanceled 任务已被取消。
	ErrTaskCanceled = dthread.ErrTaskCanceled

	// ErrProxyNotStarted 代理池尚未启动。
	ErrProxyNotStarted = dproxy.ErrNotStarted
	// ErrProxyClosed 代理池已关闭。
	ErrProxyClosed = dproxy.ErrClosed
	// ErrProxyGetTimeout 获取代理超时。
	ErrProxyGetTimeout = dproxy.ErrGetTimeout
	// ErrProxyNoLink 代理链接源为空或无效。
	ErrProxyNoLink = dproxy.ErrNoLink
)

// LogConfig 日志配置（控制台/文件/级别/轮转）。
type LogConfig = dlog.Config
