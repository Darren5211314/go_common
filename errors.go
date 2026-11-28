package darren

import (
	"gitee.com/darren8/go-private-modules/internal/dcrypto"
	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dip"
	"gitee.com/darren8/go-private-modules/internal/djs"
	"gitee.com/darren8/go-private-modules/internal/djson"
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
	// ErrTLSProfile TLS 指纹名未知或参数非法。
	ErrTLSProfile = dhttp.ErrTLSProfile
	// ErrEmptyUpload 上传内容为空。
	ErrEmptyUpload = dhttp.ErrEmptyUpload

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

	// ErrKeyLen 密钥长度不合法。
	ErrKeyLen = dcrypto.ErrKeyLen
	// ErrIVLen IV 长度不合法。
	ErrIVLen = dcrypto.ErrIVLen
	// ErrPadding 填充方式不合法或去填充失败。
	ErrPadding = dcrypto.ErrPadding
	// ErrCiphertext 密文格式或长度不合法。
	ErrCiphertext = dcrypto.ErrCiphertext
	// ErrInvalidData 输入数据不合法。
	ErrInvalidData = dcrypto.ErrInvalidData
	// ErrRSAKey RSA 密钥解析或格式失败。
	ErrRSAKey = dcrypto.ErrRSAKey
	// ErrSM2Key SM2 密钥解析或格式失败。
	ErrSM2Key = dcrypto.ErrSM2Key

	// ErrInvalidJSON JSON 文本非法。
	ErrInvalidJSON = djson.ErrInvalidJSON

	// ErrJSEngineClosed JS 引擎已关闭。
	ErrJSEngineClosed = djs.ErrClosed
	// ErrJSEmptyCode 脚本代码为空。
	ErrJSEmptyCode = djs.ErrEmptyCode
	// ErrJSEmptyVarName 变量名为空。
	ErrJSEmptyVarName = djs.ErrEmptyVarName
	// ErrJSVarNotFound 变量不存在。
	ErrJSVarNotFound = djs.ErrVarNotFound
	// ErrJSTypeMismatch 变量类型不匹配。
	ErrJSTypeMismatch = djs.ErrTypeMismatch
	// ErrJSUnsupportedEngine 不支持的 JS 引擎类型。
	ErrJSUnsupportedEngine = djs.ErrUnsupportedEngine

	// ErrIPNotLoaded IP 库尚未加载。
	ErrIPNotLoaded = dip.ErrNotLoaded
)

// LogConfig 日志配置（控制台/文件/级别/轮转）。
type LogConfig = dlog.Config
