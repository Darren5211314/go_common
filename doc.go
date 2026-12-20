// Package darren 是面向 Windows exe 与 Ubuntu 等 Linux 项目的个人工具库。
//
// 调用方只导入根包，通过命名空间对象使用方法，例如：
//
//	darren.Text.LeftOf("abc_123", "_")
//	darren.Time.Now(false)
//
// # 命名约定
//
// 对外标识均为英文 PascalCase（Text / LeftOf / Create / Session 等）。注释可用中文。
// 不要使用小写 string、time、file 作为命名空间名（无法导出，且与内置类型/标准库冲突）。
//
// # 错误约定
//
// Text（TextNS）方法在找不到内容、空输入等情况下返回空字符串，不返回 error。
// 加解密、文件、系统调用等后续能力返回 (结果, error)。
// 各模块的哨兵错误在根包导出（如 ErrEmptyURL / ErrProxyClosed / ErrTaskCanceled / ErrKeyLen），
// 可用 errors.Is 精确判断；不同模块同名错误已加前缀（ErrThread* / ErrProxy* / ErrJS*）。
//
// # 日志配置
//
// 默认彩色控制台输出。需要落盘时：
//
//	darren.Log.Configure(darren.LogConfig{
//	    Level: "info", Console: true, File: "logs/app.log",
//	    MaxSizeMB: 100, MaxBackups: 5, Compress: true,
//	})
//	darren.Log.SetLevel("debug")   // 动态调级别，输出目标不变
//	darren.Log.SetFile("")         // 关闭文件输出
//	darren.Log.Sync()
//
// 文件输出为 JSON 行，按大小轮转；MaxBackups<0 表示不清理历史文件。
//
// # 文本约定
//
// 字符串按 UTF-8 字符（rune）处理，不按字节切片，避免中文被截断。
// Find、Mid 的位置从 1 起算；找不到或非法参数返回 0 / 空串。
// Random 在小写/大写/数字开关全为 false 时默认使用「小写字母 + 数字」。
// GetSmsCode(短信, 位数) / GetSmsCodeDetail：按完整位数提取数字验证码（4～8），
// 会做 HTML 实体/全角数字/JSON 字符串预处理，并过滤日期时间等干扰；冲突返回空串。
//
// # 时间约定
//
// Now(取十位)：true 为秒（约 10 位），false 为毫秒（约 13 位，默认写法传 false）。
// FormatUnix 自动识别 10/13 位时间戳。
// 输出格式只使用通配符（如 yyyy-mm-dd hh:mm:ss）。
// ParseUnix / Format 自动识别输入时间文本，不必传原格式；解析失败返回 0 / 空串。
// Format 时间文本为空时使用现行时间。Sleep(毫秒) 阻塞当前协程，<=0 立即返回。
// 命名空间对象不保存可变全局状态。
//
// # 文件约定
//
// File：Size(路径, 单位) 单位为 B/KB/MB/GB/TB（1024 进制）。
// Delete 永久删除；Trash 支持 Windows 与 Linux XDG Trash。
// Move / Copy / Rename；目标父目录自动创建。
// Ext 含点；Name(路径, 带扩展名)；Exists / DirExists；Mkdir(路径)；ExeDir()。
// SaveText(路径, 分隔符, 覆盖, ...内容)：分隔符空则用 "----"（仅同次字段拼接）；自动建父目录；
// 覆盖=false 追加（默认）：记录间恰好一个换行、行末有 \n；true 覆盖（不自动补换行），临时文件原子替换；UTF-8。
// 同一进程内对同一文件的并发写入安全（按路径分片加锁）；跨进程写同一文件需调用方另行加锁。
//
// # 日志约定
//
//	darren.Log.Debug("调试", "键", 值)
//	darren.Log.Info("消息", "键", 值)
//	darren.Log.Error("失败", "错误", err)
//	darren.Log.Infof("码=%d", 500)
//
// 级别：Log.Debug / Info / Warn / Error / DPanic / Panic / Fatal（及对应 *f）。
// DPanic 开发环境随后 panic；Panic 打日志后 panic；Fatal 打日志后退出。
// 首次调用自动初始化（zap 彩色控制台）。
// 带源码文件名与行号，时间为 yyyy-mm-dd hh:mm:ss.SSS。不要使用 fmt.Print。
//
// # 加解密约定
//
// 命名空间：AES、DES、DES3、SM4、SM2、RC4、Hash、HMAC、CRC、RSA。
// 模式写进方法名：EncryptCBC / EncryptECB / EncryptGCM；每个方法一套签名，Fmt/Padding 传空串用默认。
//
// 编码常量：darren.Hex / Base64 / UTF8 / Upper；填充：PKCS7 / Zero / None。
// 对称默认（对齐 CryptoJS）：密钥/IV=UTF8，密文=Base64，填充=PKCS7。
// 例：darren.AES.EncryptCBC(明文, key, iv, "", "", "", "")；
// hex 时：EncryptCBC(..., darren.Hex, darren.Hex, darren.Hex, darren.PKCS7)。
// GCM 返回「密文||tag」；nonce 单独传。ECB 不安全，仅兼容旧协议。
//
// RSA 默认密文/签名=Base64；密钥支持 PEM 或裸 SPKI/PKCS8 Base64（JSEncrypt）。
// Encrypt/Decrypt=PKCS#1 v1.5；新数据用 EncryptOAEP/DecryptOAEP。
// EncryptNoPadding/DecryptNoPadding 仍为定长 hex 块（模长），仅兼容旧协议。
//
// Hash：Hash.MD5(data, outFmt)，空=小写 Hex；大写用 darren.Upper，也可用 Base64。
// HMAC：SHA1/SHA256/SHA512(data, key, keyFmt, outFmt)，空=UTF8 密钥 + Hex 输出。
// 国密：Hash.SM3；SM4 同对称约定；SM2 密钥/密文/签名仍为 hex（国密工具链习惯）。
// RC4 默认 UTF-8 密钥、Base64 密文；已不安全，仅供逆向。
// Text.RandomFrom(字符集, n) 按自定义字符集取随机串。
//
//	密文, _ := darren.AES.EncryptCBC("hello", "0123456789abcdef", "0102030405060708", "", "", "", "")
//	摘要 := darren.Hash.MD5("abc", "")
//	本机 := darren.IP.Local()
//
// # JS 约定
//
// JS.Create("goja"|"v8"|"" ) 得到有状态引擎；空=goja。
// 默认仅 goja；根模块不含 v8go。启用 V8：依赖并空白导入 gitee.com/darren8/go-private-modules/jsv8
//（独立子模块，会拉取预编译 libv8；需 CGO_ENABLED=1 且非 Windows）。未导入时 Create("v8") 返回明确错误。
// SetVar / Eval / EvalContext / EvalFile / EvalFileContext / GetString / GetInt / GetFloat / GetBool / Close。
// EvalContext 取消会中断脚本：goja 中断后可继续复用，v8 中断后引擎自动关闭。
// 单实例内部互斥锁，多 goroutine 共用安全但串行；高并发请多实例。
//
// # Sync 约定
//
// Sync.NewMutex / NewRWMutex / NewAtomicInt / NewAtomicIntValue。
// 互斥：Lock Unlock TryLock；读写：RLock RUnlock Lock Unlock TryRLock TryLock；原子：Add Sub Get Set CompareAndSwap。
//
// # Codec 约定
//
// Codec.URLEncode / URLDecode（query 组件，空格为 %20）；失败解码返回空串。
// GetParam(rawURL, key) 取查询参数；支持完整 URL 或纯 a=1&b=2；找不到返回空串。
// NewQuery().SetDefault(key, val, def)：val 空（"" 或整数<=0）用 def，最终仍空则跳过；Values() 得 url.Values。
// Base64Encode / Base64Decode（StdEncoding）；Base64URLEncode / Base64URLDecode（RawURLEncoding）。
// HexEncode / HexDecode（小写）；IsUTF8；ToGBK / FromGBK 返回 (结果, error)。
// 字符集：DetectCharset(Content-Type, 字节) 按 BOM → Content-Type → HTML meta → UTF-8 → gb18030 推断；
// ToUTF8(字节, 字符集) 转 UTF-8；AutoToUTF8 一步完成；Convert 支持 gbk/big5/shift_jis/windows-1252 等互转。
//
// # JSON 约定
//
// 路径用点号分隔，数组下标为数字段（data.tags.0）。
// 取值找不到或非法返回空字符串 / 0 / false；SetString/SetInt/… 写回新 JSON 并创建中间节点。
// Compact / Pretty 非法输入返回空串。
// 解析拒绝首个 JSON 值之后的非空白垃圾（如 {"a":1}xxx）；仅尾部空白仍合法。
// 需要对同一文本反复读写时用 JSON.Parse 得到 *Document（只解析一次）：
//
//	doc, _ := darren.JSON.Parse(text)
//	doc.GetString("user.name")
//	doc.SetInt("user.age", 18)
//	text = doc.JSON()
//
// # QR 约定
//
// Generate 返回 PNG Base64（无 data: 前缀）；GenerateFile 写 PNG。
// ParseFile / ParseBase64 解析出文本；边长 <=0 默认 256；纠错固定 Medium。
//
// # IP 约定
//
// Random 生成公网风格 IPv4；Local 取首个非回环非 link-local 的 IPv4。
// Public(接口) (string, error)：按编号单源取公网 IP（约 3s）；未知编号/网络/解析失败均返回 error。
// PublicFirst(接口...)：按序尝试，空参数默认 14→7→2→1→4。
// 1=3322 2=gdt 3=qq-checktime 4=pconline 5=ipinfo 6=icanhazip-v4 7=126-locate
// 8=httpbin 9=ip-api-demo 10=ipip 11=qq-ip2city 12=icanhazip 13=api64-ipify
// 14=126-mailsrv（https://126.com/fgw/mailsrv-ipdetail/detail）。
// 地区查询：LoadDefaultDB()（data/ip2region_v4.xdb）或 LoadDB(路径)，再 Get(ip)；xdb 不嵌入仓库。
// HTTP 直连复用 KeepAlive Transport；代理请求禁用 KeepAlive。
//
// # Proxy 约定
//
// Proxy.Create 得到有状态池；SetProxy / SetPoolNum / SetVerify / SetVerifyTimeout / SetTTL / SetBanTTL /
// SetVerifyWorkers / SetGetInterval / SetVerifyURL / SetProxyType / SetLog；
// Start 后 GetProxy(waitTime)（-1 无限等，>=0 超时秒）；Remove(proxy)；Stats；Close。默认输出运行日志，SetLog(false) 关闭。
// Remove 删除池内代理并默认冷却 5 分钟（SetBanTTL 可改；<=0 只删不冷却），冷却期内不会重新入池。
// HTTP ProxyViaPool 请求失败时会自动 Remove，避免刚连不上的 IP 立刻再被取到。
// Stats：LinkCount（链接获取）、PoolCount（池剩余）、GetCount（取出次数）、VerifyOK/Fail、Verifying、Expired。
// 过期仅在获取时剔除；仅在可用数低于容量时按获取间隔补充。支持 http/https/socks5。
//
// # Thread 约定
//
// Thread.Create(最大线程数) 后 Start；Post(无返回) / PostTask(可 Wait)；Pause/Resume；
// SetMaxWorkers 动态扩缩；Stop 排空队列；ForceStop 丢弃排队（不强杀执行中任务）。
// panic 计入失败数，不拖垮池子。TaskContext 在强制停止时会被 cancel。
//
// # HTTP 约定
//
// HTTP.Send / HTTP.SendContext / HTTP.NewSession / HTTP.SetProxyPool（共用默认客户端）。
// SendOptions：Context、Data、Cookie、Headers、NoRedirect、UseProxy、ProxyMode、Proxy、MaxRetries、RetryBackoffMs、Timeout、CloseMergeCookie、Fingerprint、OnProgress。
// Context 为空用 context.Background；也可用 SendContext/Session.SendContext 传入超时或取消。
// ProxyMode：direct 强制直连；pool（常量 ProxyViaPool）必须从代理池取（拿不到返回 ErrProxyRequired；Session 粘性，重试换新池 IP）；
// manual 使用 Proxy 指定地址（为空返回 ErrProxyAddrEmpty；重试仍用同一 IP，不回落池）。
// ProxyMode 为空时按 UseProxy/Proxy 推断：UseProxy=false→direct，true 且 Proxy 非空→manual，否则 pool。
// Timeout/MaxRetries 未填或 <=0 用内置默认（10s / 3 次尝试）；MaxRetries=1 表示不重试；CloseMergeCookie 默认 false（合并）。
// 可重试失败默认指数退避（RetryBackoffMs：0=200ms 基数，封顶 2s；<0=零间隔）；父 Context 已取消/超时时不再重试。
// OnProgress(HTTPRequestProgress)：可选过程回调；Phase=get_proxy|send|retry|done。
// get_proxy 在真正 GetProxy 前触发；随后 send/done 带 ProxyWaitMs（等池耗时，sticky 命中为 0）。
// retry/done 可带 StatusCode、ElapsedMs（本次 doOnce）；回调内勿阻塞。
// Data：nil/空串无 body；[]byte/string 原样；map[string]string 或 url.Values 为表单；
// map[string]any、struct、slice 自动 JSON；*Form/Form 为 multipart（支持文件上传）。
// 自动解压 br/gzip/deflate；文本响应按 Content-Type/meta 探测字符集并转为 UTF-8（GetCharset 返回原字符集）。
// Cookie 支持 a=1; b=2 与 a=1&b=2；值中勿含未编码的 &。
// NoRedirect=false 跟随重定向时跨跳累积 Cookie（跨域仍带回）；空值（P_ck_ctl=）不合并、不序列化。
// GetLocation：仅 NoRedirect=true 时返回 Location 头；跟随重定向时为空。
// Session 自动写回：锁内 merge 本次 opts.Cookie 与响应 Set-Cookie（并发 Send 不互相整表覆盖）。
// Session.SetCookie 用整串覆盖会话 Cookie（同样跳过空值）。
// 直连复用 KeepAlive；代理禁用 KeepAlive。仅超时/连接/代理/TLS 及 502/503/504 可重试。
// Response：GetStatusCode、GetBody（惰性缓存，重复调用不反复拷贝）、GetBytes（不拷贝）、GetLocation、GetSetCookie、GetCookie、GetHeaders、GetHeader、GetUseProxy、GetElapsedMs、GetCharset。
//
// # 指纹约定
//
// SendOptions.Fingerprint 为空时使用标准 net/http；字符串指定内置指纹（TLS.Profiles 可枚举，TLS.Default 为默认值）；
// *TLSProfile 可追加 ForceHTTP1 / InsecureSkipVerify / RandomExtensionOrder，或通过 Spec 自定义 ClientHello。
// 指纹客户端基于 tls-client（uTLS + fhttp），TLS 与 HTTP/2 指纹与所选浏览器一致，仍为纯 Go、无 CGO。
// 每次指纹请求结束后 CloseIdleConnections，避免重试堆客户端。
// 同一 Send 可同时使用指纹与代理。可通过 https://tls.peet.ws/api/all 自查 JA3/JA4 与 H2 指纹。
//
//	darren.HTTP.Send("GET", url, darren.SendOptions{Fingerprint: "chrome_133"})
//	darren.HTTP.Send("GET", url, darren.SendOptions{
//	    Fingerprint: &darren.TLSProfile{Name: "chrome_133", ForceHTTP1: true},
//	})
//
// # 下载约定
//
// Download.File(url, path, opts)：opts 可省略。支持 Resume 断点续传（.part + .part.meta）、Concurrency 分片并发、
// LimitKBps 全局限速、Progress 进度回调、Proxy 代理与 Fingerprint 指纹。
// 仅当 .part.meta 标记 complete 时才把满尺寸 .part 当作下完；残缺 Truncate 文件会清掉重下。
// path 传目录（已存在目录或以 / \ 结尾）时自动取 URL 文件名。
// 服务端不支持 Range 时自动降级为单连接；失败按 Retries 重试（默认 3 次）。
// Fingerprint 客户端用后 CloseIdleConnections，避免连接池泄漏。
//
//	darren.Download.File(url, "data/", darren.DownloadOptions{
//	    Resume: true, Concurrency: 4, LimitKBps: 2048,
//	    Progress: func(done, total int64) { /* 进度 */ },
//	})
//
// # Phone 约定
//
// Phone.New(PhoneConfig) 创建接码客户端；不自动登录。Platform 空=haozhu。
// Login / GetSummary / GetPhone / GetMessage（轮询，默认 20 次×3s，可 OnProgress）/
// CancelRecv / AddBlacklist / GetToken。
//
//	c, _ := darren.Phone.New(darren.PhoneConfig{User: "u", Pass: "p", BaseURL: "https://xxx/sms"})
//	c.Login()
//	c.GetPhone(1000, darren.PhoneGetOpts{})
//	c.GetMessage(1000, "13800138000", darren.PhoneMessageWaitOpts{
//	    OnProgress: func(p darren.PhoneMessageProgress) { /* 第几次/状态 */ },
//	})
//
// # OCR 约定
//
// OCR.TT.New(OCRTTConfig) 创建套套客户端；AppKey 必填。
// Points 查点数；Geetest 极验（/recognize 后轮询 /results，间隔默认 2s、下限 1s、最长 60s）；
// Yidun 易盾（/recognize2，itemid 默认 500）；Tencent 腾讯（/recognize3，itemid 默认 300）；
// X82y（/recognize3，itemid 默认 200，Referer 与 APIURL 至少一项）。
// 后续平台以 OCR.XX 并列，不共用 Opts。返回 Result[T]；套套 status=1 映射为 CodeOK=200。
// 表单 Proxy 为打码机出口代理，不走 darren.HTTP 代理池。
//
//	cli, _ := darren.OCR.TT.New(darren.OCRTTConfig{AppKey: "..."})
//	cli.Points()
//	cli.Geetest(darren.OCRTTGeetestOpts{GT: "...", ItemID: "..."})
//
// # Result 约定
//
// 统一返回信封 Result[T]：既可作业务方法返回值，也可 JSON 输出给接口/前端。
// 字段：code / msg / data（omitempty）。成功码固定 CodeOK=200，其它码均为失败；业务码由调用方自定义。
// 内部 err 仅供服务端日志（json:"-"），不序列化。
//
//	r := darren.OK(user)
//	r := darren.OKMsg("创建成功", id)
//	r := darren.Fail[User](1001, "余额不足", err)
//	r := darren.FailData(1001, "余额不足", old, err)
//	r := darren.Of(200, "ok", user)
//	r := darren.FromErr[User](err)
//
// 判读：r.IsOK() / r.IsFail() / r.Get() / r.Must() / r.Err() / r.JSON()。
// Fail 误传 code=200 时自动改为 1，避免伪成功。
//
// # 扩展方式
//
// 新增能力步骤：internal 实现 + ns.go 定义 XxxNS/方法 → 测试 → darren.go 未导出别名与 var → 更新本文件。
// import 路径必须是 ASCII（例如 internal/text、internal/dcrypto）。
// Windows / Linux 专有 API 使用文件名 build tag（xxx_windows.go / xxx_linux.go）拆分。
package darren
