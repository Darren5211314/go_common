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

// 有状态类型别名（调用方需要写类型名）。

type ThreadPool = dthread.ThreadPool
type ThreadStats = dthread.ThreadStats
type Task = dthread.Task

type Session = dhttp.Session
type Response = dhttp.Response
type SendOptions = dhttp.SendOptions
type TLSProfile = dhttp.TLSProfile
type TLSSpec = dhttp.TLSSpec

type DownloadOptions = dload.Options
type DownloadResult = dload.Result

type Mutex = dsync.Mutex
type RWMutex = dsync.RWMutex
type AtomicInt = dsync.AtomicInt

type ProxyPool = dproxy.ProxyPool
type ProxyStats = dproxy.ProxyStats

// 命名空间入口。

var (
	Text     textNS
	Time     timeNS
	File     fileNS
	Thread   threadNS
	HTTP     httpNS
	TLS      tlsNS
	Download downloadNS
	Sync     syncNS
	Codec    codecNS
	Proxy    proxyNS
	Log      logNS
)
