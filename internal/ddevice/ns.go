package ddevice

import "gitee.com/darren8/go-private-modules/internal/dresult"

// DeviceNS 设备信息命名空间。
type DeviceNS struct{}

// Collect 一次采集全部设备字段。
func (DeviceNS) Collect() dresult.Result[*Info] { return Collect() }

// CollectCached 返回进程内缓存的设备信息。
func (DeviceNS) CollectCached() dresult.Result[*Info] { return CollectCached() }

// ID 返回 MD5(DiskId)。
func (DeviceNS) ID() string { return ID() }

// IDFrom 对已有 Info 计算 MD5(DiskId)。
func (DeviceNS) IDFrom(info *Info) string { return IDFrom(info) }

// Fingerprint 设备指纹；parts 空则用默认 OsVersion+BoardProduct+CpuModel+DiskId。
func (DeviceNS) Fingerprint(parts ...string) string { return Fingerprint(parts...) }

// FingerprintFrom 对已有 Info 计算设备指纹。
func (DeviceNS) FingerprintFrom(info *Info, parts ...string) string {
	return FingerprintFrom(info, parts...)
}

// OsVersion 系统短名称。
func (DeviceNS) OsVersion() string { return OsVersion() }

// Arch CPU 架构。
func (DeviceNS) Arch() string { return Arch() }

// Hostname 主机名。
func (DeviceNS) Hostname() string { return Hostname() }

// GpuModel 显卡型号。
func (DeviceNS) GpuModel() string { return GpuModel() }

// BoardVendor 主板厂商。
func (DeviceNS) BoardVendor() string { return BoardVendor() }

// BoardProduct 主板型号。
func (DeviceNS) BoardProduct() string { return BoardProduct() }

// CpuModel CPU 型号。
func (DeviceNS) CpuModel() string { return CpuModel() }

// DiskId 系统盘序列号。
func (DeviceNS) DiskId() string { return DiskId() }

// DiskModel 系统盘型号。
func (DeviceNS) DiskModel() string { return DiskModel() }
