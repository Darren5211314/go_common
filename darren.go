package darren

import (
	"gitee.com/darren8/go-private-modules/internal/dcodec"
	"gitee.com/darren8/go-private-modules/internal/dcrypto"
	"gitee.com/darren8/go-private-modules/internal/ddevice"
	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dip"
	"gitee.com/darren8/go-private-modules/internal/djs"
	"gitee.com/darren8/go-private-modules/internal/djson"
	"gitee.com/darren8/go-private-modules/internal/dload"
	"gitee.com/darren8/go-private-modules/internal/dlog"
	"gitee.com/darren8/go-private-modules/internal/dnetwork"
	"gitee.com/darren8/go-private-modules/internal/docr"
	"gitee.com/darren8/go-private-modules/internal/dproxy"
	"gitee.com/darren8/go-private-modules/internal/dqr"
	"gitee.com/darren8/go-private-modules/internal/dresult"
	"gitee.com/darren8/go-private-modules/internal/dsync"
	"gitee.com/darren8/go-private-modules/internal/dthread"
	"gitee.com/darren8/go-private-modules/internal/dtime"
	"gitee.com/darren8/go-private-modules/internal/phone"
	"gitee.com/darren8/go-private-modules/internal/text"
)

// 命名空间类型：根包未导出，避免补全出现 AES / AESNS 成对；调用方只用变量入口。

type textNS = text.TextNS

// SmsCodeCandidate 短信验证码候选及评分详情。
type SmsCodeCandidate = text.SmsCodeCandidate

// SmsCodeResult 短信验证码提取结构化结果。
type SmsCodeResult = text.SmsCodeResult
type timeNS = dtime.TimeNS
type fileNS = dfile.FileNS

type aesNS = dcrypto.AESNS
type desNS = dcrypto.DESNS
type des3NS = dcrypto.DES3NS
type hashNS = dcrypto.HashNS
type hmacNS = dcrypto.HMACNS
type crcNS = dcrypto.CRCNS
type rsaNS = dcrypto.RSANS
type sm4NS = dcrypto.SM4NS
type sm2NS = dcrypto.SM2NS
type rc4NS = dcrypto.RC4NS

type jsonNS = djson.JSONNS
type qrNS = dqr.QRNS
type ipNS = dip.IPNS

type proxyNS = dproxy.ProxyNS
type threadNS = dthread.ThreadNS
type httpNS = dhttp.HTTPNS
type tlsNS = dhttp.TLSNS
type downloadNS = dload.DownloadNS
type jsNS = djs.JSNS
type syncNS = dsync.SyncNS
type codecNS = dcodec.CodecNS
type phoneNS = phone.PhoneNS
type logNS = dlog.LogNS
type deviceNS = ddevice.DeviceNS
type networkNS = dnetwork.NetworkNS
type ocrNS = docr.OCRNS

// ProxyPool 有状态代理池。
type ProxyPool = dproxy.ProxyPool

// ProxyStats 代理池运行统计。
type ProxyStats = dproxy.ProxyStats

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

// 代理模式（SendOptions.ProxyMode）。
const (
	// ProxyDirect 强制直连；重试仍直连。
	ProxyDirect = dhttp.ProxyDirect
	// ProxyViaPool 必须从代理池取；Session 内粘性；重试换新池 IP。
	ProxyViaPool = dhttp.ProxyViaPool
	// ProxyManual 使用 Proxy 字段指定的代理；重试仍用同一 IP，不回落池。
	ProxyManual = dhttp.ProxyManual
)

// Fmt 密钥/IV/密文编解码格式。
type Fmt = dcrypto.Fmt

// Padding 对称分组填充方式。
type Padding = dcrypto.Padding

const (
	// Hex 十六进制（小写输出）。
	Hex = dcrypto.Hex
	// Base64 标准 Base64 编解码。
	Base64 = dcrypto.Base64
	// UTF8 按原文字节解释（密钥/IV 常用）。
	UTF8 = dcrypto.UTF8
	// Upper 大写十六进制（多用于摘要输出）。
	Upper = dcrypto.Upper

	// PKCS7 PKCS#7/PKCS#5 填充（默认）。
	PKCS7 = dcrypto.PKCS7
	// Zero 零字节填充。
	Zero = dcrypto.Zero
	// None 不填充（明文须已对齐块大小）。
	None = dcrypto.None
)

var (
	// ErrProxyRequired Pool 模式但当前无可用代理。
	ErrProxyRequired = dhttp.ErrProxyRequired
	// ErrProxyAddrEmpty Manual 模式但未填代理地址。
	ErrProxyAddrEmpty = dhttp.ErrProxyAddrEmpty
)

// DownloadOptions 下载配置（路径/并发/限速等）。
type DownloadOptions = dload.Options

// DownloadResult 下载结果摘要。
type DownloadResult = dload.Result

// Engine 有状态嵌入式 JS 引擎。
type Engine = djs.Engine

// V8Backend 可选 V8 后端（通常由空白导入 jsv8 注册，无需手写）。
type V8Backend = djs.V8Backend

// V8Factory 创建 V8 后端的工厂函数。
type V8Factory = djs.V8Factory

// RegisterV8 注册 V8 工厂；一般用 import _ "…/jsv8" 即可。
func RegisterV8(f V8Factory) { djs.RegisterV8(f) }

// Document 可复用的 JSON 解析文档。
type Document = djson.Document

// Query 查询参数构建器（Codec.NewQuery）。
type Query = dcodec.Query

// Mutex 有状态互斥锁。
type Mutex = dsync.Mutex

// RWMutex 有状态读写锁。
type RWMutex = dsync.RWMutex

// AtomicInt 有状态原子 int64 计数器。
type AtomicInt = dsync.AtomicInt

// PhoneClient 统一接码客户端。
type PhoneClient = phone.Client

// PhoneConfig 接码客户端初始化配置。
type PhoneConfig = phone.Config

// PhonePlatform 接码平台标识。
type PhonePlatform = phone.Platform

// PhoneSummary 账户余额摘要。
type PhoneSummary = phone.SummaryResp

// PhoneGetOpts 取号可选筛选条件。
type PhoneGetOpts = phone.GetPhoneOpts

// PhoneInfo 取号成功返回的号码信息。
type PhoneInfo = phone.PhoneResp

// PhoneMessage 短信/验证码结果。
type PhoneMessage = phone.MessageResp

// PhoneMessageWaitOpts 轮询取验证码参数。
type PhoneMessageWaitOpts = phone.MessageWaitOpts

// PhoneMessageProgress 取码轮询进度回调参数。
type PhoneMessageProgress = phone.MessageProgress

const (
	// PhoneHaozhu 好助短信接码平台。
	PhoneHaozhu = phone.PlatformHaozhu

	// DevicePartOsVersion 指纹字段：系统短名称。
	DevicePartOsVersion = ddevice.PartOsVersion
	// DevicePartArch 指纹字段：架构。
	DevicePartArch = ddevice.PartArch
	// DevicePartHostname 指纹字段：主机名。
	DevicePartHostname = ddevice.PartHostname
	// DevicePartGpuModel 指纹字段：显卡。
	DevicePartGpuModel = ddevice.PartGpuModel
	// DevicePartBoardVendor 指纹字段：主板厂商。
	DevicePartBoardVendor = ddevice.PartBoardVendor
	// DevicePartBoardProduct 指纹字段：主板型号。
	DevicePartBoardProduct = ddevice.PartBoardProduct
	// DevicePartCpuModel 指纹字段：CPU 型号。
	DevicePartCpuModel = ddevice.PartCpuModel
	// DevicePartDiskId 指纹字段：系统盘序列号。
	DevicePartDiskId = ddevice.PartDiskId
	// DevicePartDiskModel 指纹字段：系统盘型号。
	DevicePartDiskModel = ddevice.PartDiskModel
)

// DeviceInfo 设备信息快照。
type DeviceInfo = ddevice.Info

// NetworkClient 网络验证客户端。
type NetworkClient = dnetwork.Client

// NetworkConfig 网络验证客户端配置。
type NetworkConfig = dnetwork.Config

// NetworkLoginOpts 会员登录参数。
type NetworkLoginOpts = dnetwork.LoginOpts

// NetworkRegisterOpts 注册参数。
type NetworkRegisterOpts = dnetwork.RegisterOpts

// NetworkUnbindOpts 解除绑定参数。
type NetworkUnbindOpts = dnetwork.UnbindOpts

// NetworkUseCardOpts 卡密充值参数。
type NetworkUseCardOpts = dnetwork.UseCardOpts

// NetworkFeedbackOpts 提交反馈参数。
type NetworkFeedbackOpts = dnetwork.FeedbackOpts

// NetworkVersionOpts 版本检测参数。
type NetworkVersionOpts = dnetwork.VersionOpts

// NetworkCloudFuncOpts 云函数调用参数。
type NetworkCloudFuncOpts = dnetwork.CloudFuncOpts

// NetworkReducePointsOpts 扣积分参数。
type NetworkReducePointsOpts = dnetwork.ReducePointsOpts

// NetworkRegisterGiveCardOpts 注册赠卡领取参数。
type NetworkRegisterGiveCardOpts = dnetwork.RegisterGiveCardOpts

// OCRTTClient 套套打码客户端。
type OCRTTClient = docr.TTClient

// OCRTTConfig 套套客户端配置。
type OCRTTConfig = docr.TTConfig

// OCRTTPointsData 套套账户点数。
type OCRTTPointsData = docr.TTPointsData

// OCRTTGeetestOpts 套套极验识别参数。
type OCRTTGeetestOpts = docr.TTGeetestOpts

// OCRTTGeetestData 套套极验识别结果。
type OCRTTGeetestData = docr.TTGeetestData

// OCRTTYidunOpts 套套易盾识别参数。
type OCRTTYidunOpts = docr.TTYidunOpts

// OCRTTYidunData 套套易盾识别结果。
type OCRTTYidunData = docr.TTYidunData

// OCRTTTencentOpts 套套腾讯验证码识别参数。
type OCRTTTencentOpts = docr.TTTencentOpts

// OCRTTTencentData 套套腾讯识别结果。
type OCRTTTencentData = docr.TTTencentData

// OCRTTX82yOpts 套套 x82y 识别参数。
type OCRTTX82yOpts = docr.TTX82yOpts

// OCRTTX82yData 套套 x82y 识别结果。
type OCRTTX82yData = docr.TTX82yData

// Result 统一返回信封（Go 返回值 / JSON 响应共用）。Code==200 成功。
type Result[T any] = dresult.Result[T]

// CodeOK 成功约定码；IsOK 与 Code==CodeOK 一致。业务失败码由调用方自定义。
const CodeOK = dresult.CodeOK

// OK 构造成功结果，默认文案 "ok"。
func OK[T any](data T) Result[T] {
	return dresult.OK(data)
}

// OKMsg 构造成功结果，自定义文案；msg 为空时用 "ok"。
func OKMsg[T any](msg string, data T) Result[T] {
	return dresult.OKMsg(msg, data)
}

// Of 完全自定义 code/msg/data；是否成功由 code==CodeOK 决定。
func Of[T any](code int, msg string, data T, err ...error) Result[T] {
	return dresult.Of(code, msg, data, err...)
}

// Fail 构造失败结果，Data 为零值。code 误传 CodeOK 时改为 1。
func Fail[T any](code int, msg string, err ...error) Result[T] {
	return dresult.Fail[T](code, msg, err...)
}

// FailData 构造失败结果并附带 Data。code 误传 CodeOK 时改为 1。
func FailData[T any](code int, msg string, data T, err ...error) Result[T] {
	return dresult.FailData(code, msg, data, err...)
}

// FromErr 将 error 转为结果；err 为 nil 时返回零值成功，否则 Fail(1, err.Error())。
func FromErr[T any](err error) Result[T] {
	return dresult.FromErr[T](err)
}

// 命名空间入口。
var (
	// Text 文本处理命名空间。
	Text textNS
	// Time 时间处理命名空间。
	Time timeNS
	// File 文件操作命名空间。
	File fileNS

	// AES AES 对称加解密命名空间。
	AES aesNS
	// DES DES 对称加解密命名空间。
	DES desNS
	// DES3 3DES 对称加解密命名空间。
	DES3 des3NS
	// Hash 摘要算法命名空间（MD5/SHA/SM3 等）。
	Hash hashNS
	// HMAC 消息认证码命名空间。
	HMAC hmacNS
	// CRC 校验和命名空间。
	CRC crcNS
	// RSA RSA 加解密/签名命名空间。
	RSA rsaNS
	// SM4 国密 SM4 对称加解密命名空间。
	SM4 sm4NS
	// SM2 国密 SM2 非对称加解密/签名命名空间。
	SM2 sm2NS
	// RC4 RC4 流加密命名空间（仅兼容旧协议）。
	RC4 rc4NS
	// JSON JSON 取值/设置命名空间。
	JSON jsonNS
	// QR 二维码生成/解析命名空间。
	QR qrNS
	// IP IP 工具与归属地查询命名空间。
	IP ipNS
	// Proxy 代理池命名空间。
	Proxy proxyNS
	// Thread 线程池命名空间。
	Thread threadNS
	// HTTP HTTP 客户端命名空间。
	HTTP httpNS
	// TLS TLS 指纹配置命名空间。
	TLS tlsNS
	// Download 文件下载命名空间。
	Download downloadNS
	// JS 嵌入式 JS 引擎命名空间。
	JS jsNS
	// Sync 并发同步原语命名空间。
	Sync syncNS
	// Codec 编码/解码命名空间。
	Codec codecNS
	// Phone 接码平台命名空间。
	Phone phoneNS
	// Log 日志输出与配置命名空间。
	Log logNS
	// Device 设备信息与指纹命名空间。
	Device deviceNS
	// Network 网络验证客户端命名空间。
	Network networkNS
	// OCR 打码平台命名空间（OCR.TT / 后续 OCR.XX）。
	OCR ocrNS
)
