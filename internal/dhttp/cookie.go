package dhttp

import (
	"net/http"
	"sort"
	"strings"
)

func parseCookieString(text string) map[string]string {
	result := make(map[string]string)
	text = strings.TrimSpace(text)
	if text == "" {
		return result
	}
	// 支持 a=1; b=2 与 a=1&b=2
	text = strings.ReplaceAll(text, "&", ";")
	for _, part := range strings.Split(text, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, value, ok := strings.Cut(part, "=")
		k = strings.TrimSpace(k)
		value = strings.TrimSpace(value)
		if k == "" || !ok || value == "" {
			continue // 空值（如 P_ck_ctl=）不写入
		}
		result[k] = value
	}
	return result
}

// mergeCookies 将 src 中的非空项合并进 dst（原地修改 dst）。
func mergeCookies(dst, src map[string]string) {
	for k, value := range src {
		if k == "" || strings.TrimSpace(value) == "" {
			continue // 空值不覆盖已有键
		}
		dst[k] = value
	}
}

func mergeCookieMaps(parts ...map[string]string) map[string]string {
	result := make(map[string]string)
	for _, one := range parts {
		mergeCookies(result, one)
	}
	return result
}

// cloneCookieMap 复制 Cookie 映射，返回独立可写的副本。
func cloneCookieMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, value := range src {
		dst[k] = value
	}
	return dst
}

func cookieMapToString(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k, value := range m {
		if k == "" || strings.TrimSpace(value) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	chunk := make([]string, 0, len(keys))
	for _, k := range keys {
		chunk = append(chunk, k+"="+m[k])
	}
	return strings.Join(chunk, "; ")
}

func cookiesFromResponse(header http.Header) map[string]string {
	result := make(map[string]string)
	for _, raw := range header.Values("Set-Cookie") {
		if raw == "" {
			continue
		}
		first := strings.SplitN(raw, ";", 2)[0]
		k, value, ok := strings.Cut(first, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		value = strings.TrimSpace(value)
		if k == "" || value == "" {
			continue // 空值 Set-Cookie 不合并
		}
		result[k] = value
	}
	return result
}
