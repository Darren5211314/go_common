package ddevice

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
)

// Info 设备信息快照（跨平台 9 字段）。
type Info struct {
	OsVersion    string `json:"OsVersion"`
	Arch         string `json:"Arch"`
	Hostname     string `json:"Hostname"`
	GpuModel     string `json:"GpuModel"`
	BoardVendor  string `json:"BoardVendor"`
	BoardProduct string `json:"BoardProduct"`
	CpuModel     string `json:"CpuModel"`
	DiskId       string `json:"DiskId"`
	DiskModel    string `json:"DiskModel"`
}

// 指纹参与字段常量（与 Info 字段名一致）。
const (
	PartOsVersion    = "OsVersion"
	PartArch         = "Arch"
	PartHostname     = "Hostname"
	PartGpuModel     = "GpuModel"
	PartBoardVendor  = "BoardVendor"
	PartBoardProduct = "BoardProduct"
	PartCpuModel     = "CpuModel"
	PartDiskId       = "DiskId"
	PartDiskModel    = "DiskModel"
)

// 规范拼接顺序（Fingerprint 内部按此序，与调用方传入顺序无关）。
var partOrder = []string{
	PartOsVersion,
	PartArch,
	PartHostname,
	PartGpuModel,
	PartBoardVendor,
	PartBoardProduct,
	PartCpuModel,
	PartDiskId,
	PartDiskModel,
}

// 默认指纹字段：OsVersion + BoardProduct + CpuModel + DiskId。
var defaultFingerprintParts = []string{
	PartOsVersion,
	PartBoardProduct,
	PartCpuModel,
	PartDiskId,
}

// cleanValue 清洗占位/无效硬件字符串。
func cleanValue(s string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return ""
	}
	low := strings.ToLower(t)
	switch low {
	case "none", "n/a", "na", "null", "unknown", "default string",
		"to be filled by o.e.m.", "to be filled by o.e.m",
		"system serial number", "system product name", "system manufacturer":
		return ""
	}
	// 全 0 / 占位序列号
	compact := strings.ReplaceAll(strings.ReplaceAll(t, "_", ""), ".", "")
	compact = strings.ReplaceAll(compact, "-", "")
	if compact != "" && strings.Trim(compact, "0") == "" {
		return ""
	}
	if strings.HasPrefix(low, "0000_0000") {
		return ""
	}
	return t
}

func (info *Info) field(part string) string {
	if info == nil {
		return ""
	}
	switch part {
	case PartOsVersion:
		return info.OsVersion
	case PartArch:
		return info.Arch
	case PartHostname:
		return info.Hostname
	case PartGpuModel:
		return info.GpuModel
	case PartBoardVendor:
		return info.BoardVendor
	case PartBoardProduct:
		return info.BoardProduct
	case PartCpuModel:
		return info.CpuModel
	case PartDiskId:
		return info.DiskId
	case PartDiskModel:
		return info.DiskModel
	default:
		return ""
	}
}

func md5Hex(s string) string {
	if s == "" {
		return ""
	}
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// IDFrom 仅用 DiskId 生成设备锚点 MD5；DiskId 空则返回空串。
func IDFrom(info *Info) string {
	if info == nil {
		return ""
	}
	return md5Hex(strings.TrimSpace(info.DiskId))
}

// FingerprintFrom 按 parts 生成设备指纹 MD5；parts 空则用默认四字段。
// 内部按规范序拼接，空值跳过；与传入顺序无关。
func FingerprintFrom(info *Info, parts ...string) string {
	if info == nil {
		return ""
	}
	selected := map[string]struct{}{}
	if len(parts) == 0 {
		for _, p := range defaultFingerprintParts {
			selected[p] = struct{}{}
		}
	} else {
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			selected[p] = struct{}{}
		}
		if len(selected) == 0 {
			return ""
		}
	}
	var b strings.Builder
	first := true
	for _, p := range partOrder {
		if _, ok := selected[p]; !ok {
			continue
		}
		v := strings.TrimSpace(info.field(p))
		if v == "" {
			continue
		}
		if !first {
			b.WriteByte('|')
		}
		b.WriteString(v)
		first = false
	}
	return md5Hex(b.String())
}

// normalizeOsVersion 去掉 Microsoft 前缀与 Build 后缀等，保留短名称。
func normalizeOsVersion(s string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return ""
	}
	t = strings.TrimPrefix(t, "Microsoft ")
	// 去掉 "(Build xxx)" / "Build xxx"
	if i := strings.Index(strings.ToLower(t), "(build"); i >= 0 {
		t = strings.TrimSpace(t[:i])
	}
	return strings.TrimSpace(t)
}
