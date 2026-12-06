package dhttp

import (
	"net/http"
	"strings"
)

// Response HTTP 响应封装（只读，nil 安全）。
type Response struct {
	statusCode  int         // HTTP 状态码
	body        []byte      // 响应体（最多 32MB）
	bodyStr     string      // GetBody 惰性缓存
	bodyStrOK   bool        // 是否已缓存（区分已缓存空串与未转换）
	redirectURL string      // 仅 NoRedirect 时存 Location 头；跟随重定向时为空
	setCookie   string      // 本次响应的 Set-Cookie
	allCookie   string      // 合并后的完整 Cookie 串
	headers     http.Header // 响应头
	useProxy    string      // 本次请求实际使用的代理；空表示直连
	elapsedMs   int64       // 请求耗时（毫秒，最小 1）
	charset     string      // 响应文本的原始字符集（已自动转为 UTF-8）
}

// GetStatusCode 返回 HTTP 状态码；接收方为 nil 时返回 0。
func (r *Response) GetStatusCode() int {
	if r == nil {
		return 0
	}
	return r.statusCode
}

// GetBody 返回响应体文本；首次转换后缓存，后续调用不再拷贝。
func (r *Response) GetBody() string {
	if r == nil {
		return ""
	}
	if r.bodyStrOK {
		return r.bodyStr
	}
	r.bodyStr = string(r.body)
	r.bodyStrOK = true
	return r.bodyStr
}

// GetBytes 返回响应体原始字节（不拷贝）。
func (r *Response) GetBytes() []byte {
	if r == nil {
		return nil
	}
	return r.body
}

// GetLocation 禁止跟随时返回 Location 头；跟随重定向时返回空。
func (r *Response) GetLocation() string {
	if r == nil {
		return ""
	}
	return r.redirectURL
}

// GetSetCookie 返回本次响应的 Set-Cookie 头（多项以 "; " 拼接）。
func (r *Response) GetSetCookie() string {
	if r == nil {
		return ""
	}
	return r.setCookie
}

// GetCookie 返回请求过程中合并后的完整 Cookie 串。
func (r *Response) GetCookie() string {
	if r == nil {
		return ""
	}
	return r.allCookie
}

// GetHeaders 返回响应头副本（键为原始大小写）。
func (r *Response) GetHeaders() map[string][]string {
	if r == nil || r.headers == nil {
		return map[string][]string{}
	}
	result := make(map[string][]string, len(r.headers))
	for k, value := range r.headers {
		clone := append([]string(nil), value...)
		result[k] = clone
	}
	return result
}

// GetHeader 返回指定响应头的值（多值以 ", " 拼接，不区分大小写）。
func (r *Response) GetHeader(name string) string {
	if r == nil || r.headers == nil {
		return ""
	}
	values := r.headers.Values(name)
	if len(values) == 0 {
		// 兼容大小写：遍历
		keyLower := strings.ToLower(name)
		for curKey, cur := range r.headers {
			if strings.ToLower(curKey) == keyLower {
				return strings.Join(cur, ", ")
			}
		}
		return ""
	}
	return strings.Join(values, ", ")
}

// GetUseProxy 返回本次请求实际使用的代理 URL；空串表示直连。
func (r *Response) GetUseProxy() string {
	if r == nil {
		return ""
	}
	return r.useProxy
}

// GetElapsedMs 返回本次请求耗时（毫秒）。
func (r *Response) GetElapsedMs() int64 {
	if r == nil {
		return 0
	}
	return r.elapsedMs
}

// GetCharset 返回响应文本的原始字符集（GetBody 已自动转为 UTF-8）。
func (r *Response) GetCharset() string {
	if r == nil {
		return ""
	}
	return r.charset
}
