//go:build linux

package ddevice

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func collectPlatform() (*Info, error) {
	info := &Info{
		OsVersion:    readPrettyName(),
		BoardVendor:  readSysFile("/sys/class/dmi/id/board_vendor"),
		BoardProduct: readSysFile("/sys/class/dmi/id/board_name"),
		CpuModel:     readCPUModel(),
		GpuModel:     readGPUModel(),
	}
	info.DiskId, info.DiskModel = readSystemDisk()
	return info, nil
}

func readPrettyName() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			v := strings.TrimPrefix(line, "PRETTY_NAME=")
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}

func readSysFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return cleanValue(string(b))
}

func readCPUModel() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return cleanValue(parts[1])
			}
		}
	}
	return ""
}

func readGPUModel() string {
	out, err := exec.Command("lspci", "-nn").Output()
	if err != nil {
		// 无 lspci 时尝试简化
		out, err = exec.Command("lspci").Output()
		if err != nil {
			return ""
		}
	}
	lines := strings.Split(string(out), "\n")
	var candidates []string
	for _, line := range lines {
		low := strings.ToLower(line)
		if !(strings.Contains(low, "vga") || strings.Contains(low, "3d") || strings.Contains(low, "display")) {
			continue
		}
		name := parseLspciName(line)
		if name == "" {
			continue
		}
		candidates = append(candidates, name)
	}
	// 优先独立 NVIDIA/AMD
	for _, n := range candidates {
		low := strings.ToLower(n)
		if strings.Contains(low, "nvidia") || strings.Contains(low, "amd") || strings.Contains(low, "radeon") || strings.Contains(low, "geforce") {
			return n
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

var lspciIDSuffix = regexp.MustCompile(`\s*\[[0-9a-fA-F:.]+\]\s*$`)

func parseLspciName(line string) string {
	// 00:02.0 VGA compatible controller: Intel Corporation ... [8086:3e9b]
	idx := strings.Index(line, ": ")
	if idx < 0 {
		return ""
	}
	rest := line[idx+2:]
	// 再找控制器类型后的厂商名
	if i := strings.Index(rest, ": "); i >= 0 {
		rest = rest[i+2:]
	}
	rest = lspciIDSuffix.ReplaceAllString(rest, "")
	return cleanValue(rest)
}

func readSystemDisk() (serial, model string) {
	rootSrc := rootBlockDevice()
	if rootSrc != "" {
		serial = readSysFile(filepath.Join("/sys/block", rootSrc, "device/serial"))
		if serial == "" {
			serial = readSysFile(filepath.Join("/sys/block", rootSrc, "serial"))
		}
		model = readSysFile(filepath.Join("/sys/block", rootSrc, "device/model"))
		if serial != "" {
			return serial, model
		}
	}
	// 回退：枚举物理盘，取第一个有效序列号（跳过 loop/ram）
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return "", ""
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") || strings.HasPrefix(name, "sr") {
			continue
		}
		s := readSysFile(filepath.Join("/sys/block", name, "device/serial"))
		if s == "" {
			s = readSysFile(filepath.Join("/sys/block", name, "serial"))
		}
		if s == "" {
			continue
		}
		m := readSysFile(filepath.Join("/sys/block", name, "device/model"))
		return s, m
	}
	return "", ""
}

func rootBlockDevice() string {
	// findmnt -n -o SOURCE /
	if out, err := exec.Command("findmnt", "-n", "-o", "SOURCE", "/").Output(); err == nil {
		src := strings.TrimSpace(string(out))
		if b := blockFromPath(src); b != "" {
			return b
		}
	}
	// /proc/self/mountinfo 或 df
	if out, err := exec.Command("df", "-P", "/").Output(); err == nil {
		lines := bytes.Split(out, []byte("\n"))
		if len(lines) >= 2 {
			fields := strings.Fields(string(lines[1]))
			if len(fields) > 0 {
				if b := blockFromPath(fields[0]); b != "" {
					return b
				}
			}
		}
	}
	return ""
}

func blockFromPath(src string) string {
	src = strings.TrimSpace(src)
	if src == "" {
		return ""
	}
	base := filepath.Base(src)
	// nvme0n1p2 -> nvme0n1; sda1 -> sda; mmcblk0p1 -> mmcblk0
	if m := regexp.MustCompile(`^(nvme\d+n\d+)`).FindStringSubmatch(base); len(m) > 1 {
		return m[1]
	}
	if m := regexp.MustCompile(`^(mmcblk\d+)`).FindStringSubmatch(base); len(m) > 1 {
		return m[1]
	}
	if m := regexp.MustCompile(`^(sd[a-z]+|vd[a-z]+|xvd[a-z]+)`).FindStringSubmatch(base); len(m) > 1 {
		return m[1]
	}
	return ""
}
