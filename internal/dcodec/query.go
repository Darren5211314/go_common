package dcodec

import (
	"net/url"
	"strconv"
)

// Query 查询参数构建器；用 SetDefault 写入，空值自动跳过。
type Query struct {
	v url.Values
}

// NewQuery 创建空的查询参数构建器。
func NewQuery() *Query {
	return &Query{v: make(url.Values)}
}

// SetDefault 写入查询参数：val 非空用 val，否则用 def；最终仍空则不写入。
// 空判定：string 为 ""；整数（含无符号）为 <=0；不支持的类型直接忽略。
func (q *Query) SetDefault(key string, val, def any) *Query {
	if q == nil {
		return q
	}
	if q.v == nil {
		q.v = make(url.Values)
	}
	s, ok := queryEffective(val, def)
	if !ok || s == "" {
		return q
	}
	q.v.Set(key, s)
	return q
}

// Values 返回底层 url.Values（可直接给 HTTP 使用）。
func (q *Query) Values() url.Values {
	if q == nil || q.v == nil {
		return url.Values{}
	}
	return q.v
}

// Encode 等价于 Values().Encode()。
func (q *Query) Encode() string {
	return q.Values().Encode()
}

func queryEffective(val, def any) (string, bool) {
	if s, empty, ok := queryFormat(val); ok {
		if !empty {
			return s, true
		}
	} else {
		return "", false
	}
	if s, empty, ok := queryFormat(def); ok {
		if empty {
			return "", true
		}
		return s, true
	}
	return "", false
}

// queryFormat 把值格式化为字符串；empty 表示「视为空」；ok=false 表示类型不支持。
func queryFormat(v any) (s string, empty bool, ok bool) {
	switch x := v.(type) {
	case nil:
		return "", true, true
	case string:
		return x, x == "", true
	case int:
		return strconv.Itoa(x), x <= 0, true
	case int8:
		return strconv.FormatInt(int64(x), 10), x <= 0, true
	case int16:
		return strconv.FormatInt(int64(x), 10), x <= 0, true
	case int32:
		return strconv.FormatInt(int64(x), 10), x <= 0, true
	case int64:
		return strconv.FormatInt(x, 10), x <= 0, true
	case uint:
		return strconv.FormatUint(uint64(x), 10), x == 0, true
	case uint8:
		return strconv.FormatUint(uint64(x), 10), x == 0, true
	case uint16:
		return strconv.FormatUint(uint64(x), 10), x == 0, true
	case uint32:
		return strconv.FormatUint(uint64(x), 10), x == 0, true
	case uint64:
		return strconv.FormatUint(x, 10), x == 0, true
	default:
		return "", false, false
	}
}
