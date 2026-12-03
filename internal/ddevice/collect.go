package ddevice

import (
	"os"
	"runtime"
	"sync"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

var (
	cacheMu   sync.Mutex
	cacheInfo *Info
	cacheOK   bool
)

// Collect 采集设备信息；单项失败置空，整体仍返回成功。
// collectPlatform 由各平台文件实现。
func Collect() dresult.Result[*Info] {
	info, err := collectPlatform()
	if info == nil {
		info = &Info{}
	}
	fillCommon(info)
	sanitize(info)
	if err != nil {
		// 仍返回已采到的数据，附带错误信息但不标记为业务失败码冲突：
		// 约定：采集尽量成功；仅在平台函数返回致命错误且无任何字段时 Fail。
		if info.OsVersion == "" && info.Hostname == "" && info.DiskId == "" && info.CpuModel == "" {
			return dresult.Fail[*Info](1, err.Error(), err)
		}
	}
	cacheMu.Lock()
	cacheInfo = cloneInfo(info)
	cacheOK = true
	cacheMu.Unlock()
	return dresult.OK(info)
}

// CollectCached 返回进程内缓存；无缓存时等价于 Collect。
func CollectCached() dresult.Result[*Info] {
	cacheMu.Lock()
	if cacheOK && cacheInfo != nil {
		out := cloneInfo(cacheInfo)
		cacheMu.Unlock()
		return dresult.OK(out)
	}
	cacheMu.Unlock()
	return Collect()
}

// ID 返回 MD5(DiskId)；内部走 CollectCached。
func ID() string {
	r := CollectCached()
	if !r.IsOK() || r.Data == nil {
		return ""
	}
	return IDFrom(r.Data)
}

// Fingerprint 返回设备指纹；parts 空则用默认 OsVersion+BoardProduct+CpuModel+DiskId。
func Fingerprint(parts ...string) string {
	r := CollectCached()
	if !r.IsOK() || r.Data == nil {
		return ""
	}
	return FingerprintFrom(r.Data, parts...)
}

// OsVersion 系统短名称。
func OsVersion() string { return fieldOf(PartOsVersion) }

// Arch CPU 架构。
func Arch() string { return fieldOf(PartArch) }

// Hostname 主机名。
func Hostname() string { return fieldOf(PartHostname) }

// GpuModel 显卡型号。
func GpuModel() string { return fieldOf(PartGpuModel) }

// BoardVendor 主板厂商。
func BoardVendor() string { return fieldOf(PartBoardVendor) }

// BoardProduct 主板型号。
func BoardProduct() string { return fieldOf(PartBoardProduct) }

// CpuModel CPU 型号。
func CpuModel() string { return fieldOf(PartCpuModel) }

// DiskId 系统盘序列号。
func DiskId() string { return fieldOf(PartDiskId) }

// DiskModel 系统盘型号。
func DiskModel() string { return fieldOf(PartDiskModel) }

func fieldOf(part string) string {
	r := CollectCached()
	if !r.IsOK() || r.Data == nil {
		return ""
	}
	return r.Data.field(part)
}

func fillCommon(info *Info) {
	if info.Hostname == "" {
		if h, err := os.Hostname(); err == nil {
			info.Hostname = cleanValue(h)
		}
	}
	if info.Arch == "" {
		info.Arch = runtime.GOARCH
		// Windows 习惯展示 AMD64
		if runtime.GOOS == "windows" && info.Arch == "amd64" {
			info.Arch = "AMD64"
		}
	}
}

func sanitize(info *Info) {
	info.OsVersion = normalizeOsVersion(cleanValue(info.OsVersion))
	info.Arch = cleanValue(info.Arch)
	info.Hostname = cleanValue(info.Hostname)
	info.GpuModel = cleanValue(info.GpuModel)
	info.BoardVendor = cleanValue(info.BoardVendor)
	info.BoardProduct = cleanValue(info.BoardProduct)
	info.CpuModel = cleanValue(info.CpuModel)
	info.DiskId = cleanValue(info.DiskId)
	info.DiskModel = cleanValue(info.DiskModel)
}

func cloneInfo(in *Info) *Info {
	if in == nil {
		return &Info{}
	}
	out := *in
	return &out
}
