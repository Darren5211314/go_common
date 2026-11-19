package darren

import (
	"gitee.com/darren8/go-private-modules/internal/dcodec"
	"gitee.com/darren8/go-private-modules/internal/dcrypto"
	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dip"
	"gitee.com/darren8/go-private-modules/internal/djs"
	"gitee.com/darren8/go-private-modules/internal/djson"
	"gitee.com/darren8/go-private-modules/internal/dload"
	"gitee.com/darren8/go-private-modules/internal/dproxy"
	"gitee.com/darren8/go-private-modules/internal/dqr"
	"gitee.com/darren8/go-private-modules/internal/dsync"
	"gitee.com/darren8/go-private-modules/internal/dthread"
	"gitee.com/darren8/go-private-modules/internal/dtime"
	"gitee.com/darren8/go-private-modules/internal/text"
)

// 命名空间类型：根包未导出，避免补全出现 AES / AESNS 成对；调用方只用变量入口。

type textNS = text.TextNS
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

// 有状态类型别名（调用方需要写类型名）。

type ProxyPool = dproxy.ProxyPool
type ProxyStats = dproxy.ProxyStats

type ThreadPool = dthread.ThreadPool
type ThreadStats = dthread.ThreadStats
type Task = dthread.Task

type Session = dhttp.Session
type Response = dhttp.Response
type SendOptions = dhttp.SendOptions
type TLSProfile = dhttp.TLSProfile
type TLSSpec = dhttp.TLSSpec

// 代理模式（SendOptions.ProxyMode）。
const (
	ProxyDirect   = dhttp.ProxyDirect
	ProxyAuto     = dhttp.ProxyAuto
	ProxyRequired = dhttp.ProxyRequired
	ProxyManual   = dhttp.ProxyManual
)

// 加解密编码 / 填充（EncryptCBCFull 等 Full 方法使用）。
type Fmt = dcrypto.Fmt
type Padding = dcrypto.Padding

const (
	Hex    = dcrypto.Hex
	Base64 = dcrypto.Base64
	UTF8   = dcrypto.UTF8
	Upper  = dcrypto.Upper

	PKCS7 = dcrypto.PKCS7
	Zero  = dcrypto.Zero
	None  = dcrypto.None
)

// HTTP 代理相关错误，可配合 errors.Is 判断。
var (
	ErrProxyRequired  = dhttp.ErrProxyRequired
	ErrProxyAddrEmpty = dhttp.ErrProxyAddrEmpty
)

type DownloadOptions = dload.Options
type DownloadResult = dload.Result

type Engine = djs.Engine

type Document = djson.Document

type Mutex = dsync.Mutex
type RWMutex = dsync.RWMutex
type AtomicInt = dsync.AtomicInt

// 命名空间入口。

var (
	Text textNS
	Time timeNS
	File fileNS

	AES      aesNS
	DES      desNS
	DES3     des3NS
	Hash     hashNS
	HMAC     hmacNS
	CRC      crcNS
	RSA      rsaNS
	SM4      sm4NS
	SM2      sm2NS
	RC4      rc4NS
	JSON     jsonNS
	QR       qrNS
	IP       ipNS
	Proxy    proxyNS
	Thread   threadNS
	HTTP     httpNS
	TLS      tlsNS
	Download downloadNS
	JS       jsNS
	Sync     syncNS
	Codec    codecNS
)
