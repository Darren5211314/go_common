//go:build windows

package ddevice

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

type winProbe struct {
	OsVersion    string `json:"OsVersion"`
	GpuModel     string `json:"GpuModel"`
	BoardVendor  string `json:"BoardVendor"`
	BoardProduct string `json:"BoardProduct"`
	CpuModel     string `json:"CpuModel"`
	DiskId       string `json:"DiskId"`
	DiskModel    string `json:"DiskModel"`
}

func collectPlatform() (*Info, error) {
	// 注意：不可用 Go raw string（反引号）包裹含 PowerShell 反引号的脚本。
	script := strings.Join([]string{
		`$ErrorActionPreference = 'SilentlyContinue'`,
		`function Clean([string]$s) {`,
		`  if ($null -eq $s) { return '' }`,
		`  $t = $s.Trim()`,
		`  if ($t -eq '') { return '' }`,
		`  $low = $t.ToLowerInvariant()`,
		`  if ($low -in @('none','n/a','na','null','unknown','default string','to be filled by o.e.m.','to be filled by o.e.m','system serial number')) { return '' }`,
		`  if ($t -match '^(0+_*)+\.?$') { return '' }`,
		`  if ($low.StartsWith('0000_0000')) { return '' }`,
		`  $compact = ($t -replace '[_\.\-\s]','')`,
		`  if ($compact -ne '' -and ($compact -replace '0','') -eq '') { return '' }`,
		`  return $t`,
		`}`,
		`$os = Get-CimInstance Win32_OperatingSystem | Select-Object -First 1`,
		`$caption = ''`,
		`if ($os -and $os.Caption) {`,
		`  $caption = $os.Caption -replace '^Microsoft\s+',''`,
		`  $caption = ($caption -replace '\s*\(Build[^)]*\)','').Trim()`,
		`}`,
		`$bb = Get-CimInstance Win32_BaseBoard | Select-Object -First 1`,
		`$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1`,
		`$gpu = ''`,
		`$gpus = @(Get-CimInstance Win32_VideoController)`,
		`foreach ($g in $gpus) {`,
		`  $n = Clean $g.Name`,
		`  if (-not $n) { continue }`,
		`  $pnp = [string]$g.PNPDeviceID`,
		`  if ($n -match 'Virtual|IddDriver|ToDesk|Todesk|GameViewer|Basic Display|Remote|Microsoft') { continue }`,
		`  if ($pnp -notmatch '^PCI\\') { continue }`,
		`  $gpu = $n`,
		`  if ($n -match 'NVIDIA|AMD|Radeon|GeForce|Quadro|Tesla|Arc') { break }`,
		`}`,
		`if (-not $gpu) {`,
		`  foreach ($g in $gpus) {`,
		`  $n = Clean $g.Name`,
		`  if (-not $n) { continue }`,
		`  if ([string]$g.PNPDeviceID -match '^PCI\\') { $gpu = $n; break }`,
		`  }`,
		`}`,
		`$sysDrive = $env:SystemDrive`,
		`if (-not $sysDrive) { $sysDrive = 'C:' }`,
		`$diskIndex = $null`,
		`$needle = 'LogicalDisk.DeviceID="' + $sysDrive + '"'`,
		`$partLink = Get-CimInstance Win32_LogicalDiskToPartition | Where-Object { $_.Dependent -like ('*' + $needle + '*') } | Select-Object -First 1`,
		`if ($partLink -and $partLink.Antecedent -match 'Disk #(\d+)') { $diskIndex = [int]$Matches[1] }`,
		`$disks = @(Get-CimInstance Win32_DiskDrive | Sort-Object Index)`,
		`$sysDisk = $null`,
		`if ($null -ne $diskIndex) { $sysDisk = $disks | Where-Object { $_.Index -eq $diskIndex } | Select-Object -First 1 }`,
		`if (-not $sysDisk -and $disks.Count -gt 0) { $sysDisk = $disks[0] }`,
		`$diskId = ''`,
		`$diskModel = ''`,
		`if ($sysDisk) { $diskId = Clean $sysDisk.SerialNumber; $diskModel = Clean $sysDisk.Model }`,
		`if (-not $diskId) {`,
		`  foreach ($d in $disks) {`,
		`    $sid = Clean $d.SerialNumber`,
		`    if ($sid) { $diskId = $sid; $diskModel = Clean $d.Model; break }`,
		`  }`,
		`}`,
		`$obj = [pscustomobject]@{`,
		`  OsVersion = $caption`,
		`  GpuModel = $gpu`,
		`  BoardVendor = (Clean $bb.Manufacturer)`,
		`  BoardProduct = (Clean $bb.Product)`,
		`  CpuModel = (Clean $cpu.Name)`,
		`  DiskId = $diskId`,
		`  DiskModel = $diskModel`,
		`}`,
		`$json = ($obj | ConvertTo-Json -Compress)`,
		`[Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($json))`,
	}, "\n")

	out, err := runPowerShell(script)
	if err != nil {
		return &Info{}, err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
	if err != nil {
		return &Info{}, fmt.Errorf("解码 Windows 设备信息失败: %w", err)
	}
	var probe winProbe
	if err := json.Unmarshal(raw, &probe); err != nil {
		return &Info{}, fmt.Errorf("解析 Windows 设备信息失败: %w", err)
	}
	return &Info{
		OsVersion:    probe.OsVersion,
		GpuModel:     probe.GpuModel,
		BoardVendor:  probe.BoardVendor,
		BoardProduct: probe.BoardProduct,
		CpuModel:     probe.CpuModel,
		DiskId:       probe.DiskId,
		DiskModel:    probe.DiskModel,
	}, nil
}

func runPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(ee.Stderr))
			if msg == "" {
				msg = err.Error()
			}
			return "", fmt.Errorf("powershell 失败: %s", msg)
		}
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
