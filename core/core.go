// Package core 仅暴露常用基础能力（文本/时间/文件/线程池/HTTP/编码/代理池/日志）。
//
// 与根包 darren 的区别：core 不导入 JS 引擎、二维码、IP 库、国密等重依赖，
// 桌面程序只需基础能力时使用 core 可显著减小二进制体积。
package core

import (
	"gitee.com/darren8/go-private-modules/internal/dcodec"
	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dload"
	"gitee.com/darren8/go-private-modules/internal/dlog"
	"gitee.com/darren8/go-private-modules/internal/dproxy"
	"gitee.com/darren8/go-private-modules/internal/dsync"
	"gitee.com/darren8/go-private-modules/internal/dthread"
	"gitee.com/darren8/go-private-modules/internal/dtime"
	"gitee.com/darren8/go-private-modules/internal/text"
)

type textNS = text.TextNS
type timeNS = dtime.TimeNS
type fileNS = dfile.FileNS
type threadNS = dthread.ThreadNS
type httpNS = dhttp.HTTPNS
type tlsNS = dhttp.TLSNS
type downloadNS = dload.DownloadNS
type syncNS = dsync.SyncNS
type codecNS = dcodec.CodecNS
type proxyNS = dproxy.ProxyNS
type logNS = dlog.LogNS

// ThreadPool 可伸缩任务线程池。
type ThreadPool = dthread.ThreadPool

// ThreadStats 线程池瞬时与累计统计。
type ThreadStats = dthread.ThreadStats

// Task 可等待结果的任务句柄。
type Task = dthread.Task

// Session 保持 Cookie 与粘性代理的 HTTP 会话。
type Session = dhttp.Session

// Response HTTP 响应封装（只读）。
type Response = dhttp.Response

// SendOptions 单次请求可选参数。
type SendOptions = dhttp.SendOptions

// HTTPRequestProgress HTTP 请求过程进度（SendOptions.OnProgress）。
type HTTPRequestProgress = dhttp.RequestProgress

// TLSProfile TLS/浏览器指纹配置。
type TLSProfile = dhttp.TLSProfile

// TLSSpec 自定义 ClientHello 参数。
type TLSSpec = dhttp.TLSSpec

// DownloadOptions 下载配置（路径/并发/限速等）。
type DownloadOptions = dload.Options

// DownloadResult 下载结果摘要。
type DownloadResult = dload.Result

// Mutex 有状态互斥锁。
type Mutex = dsync.Mutex

// RWMutex 有状态读写锁。
type RWMutex = dsync.RWMutex

// AtomicInt 有状态原子 int64 计数器。
type AtomicInt = dsync.AtomicInt

// ProxyPool 有状态代理池。
type ProxyPool = dproxy.ProxyPool

// ProxyStats 代理池运行统计。
type ProxyStats = dproxy.ProxyStats

// 命名空间入口。
var (
	// Text 文本处理命名空间。
	Text textNS
	// Time 时间处理命名空间。
	Time timeNS
	// File 文件操作命名空间。
	File fileNS
	// Thread 线程池命名空间。
	Thread threadNS
	// HTTP HTTP 客户端命名空间。
	HTTP httpNS
	// TLS TLS 指纹配置命名空间。
	TLS tlsNS
	// Download 文件下载命名空间。
	Download downloadNS
	// Sync 并发同步原语命名空间。
	Sync syncNS
	// Codec 编码/解码命名空间。
	Codec codecNS
	// Proxy 代理池命名空间。
	Proxy proxyNS
	// Log 日志输出与配置命名空间。
	Log logNS
)
