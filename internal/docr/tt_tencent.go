package docr

import (
	"encoding/json"
	"fmt"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// TTTencentOpts 腾讯验证码识别参数。
type TTTencentOpts struct {
	ID      string // 腾讯 appId，必填
	Referer string // 触发页完整 URL，必填
	ItemID  string // 空则 300
	Proxy   string
	UA      string
	APIURL  string // 私有化域名；标准站留空
}

// TTTencentData 腾讯识别结果。
type TTTencentData struct {
	Time    int64  `json:"Time"`
	Type    string `json:"Type"`
	Ticket  string `json:"Ticket"`
	Randstr string `json:"Randstr"`
	SID     string `json:"SID"`
}

type ttTencentPayload struct {
	Type    json.RawMessage `json:"type"`
	Ticket  string          `json:"ticket"`
	Randstr string          `json:"randstr"`
	SID     string          `json:"sid"`
}

// Tencent 提交腾讯验证码识别（同步，超时 60 秒）。
func (c *TTClient) Tencent(opts TTTencentOpts) dresult.Result[TTTencentData] {
	id := strings.TrimSpace(opts.ID)
	referer := strings.TrimSpace(opts.Referer)
	if id == "" {
		return dresult.Fail[TTTencentData](1, "ID 为空")
	}
	if referer == "" {
		return dresult.Fail[TTTencentData](1, "Referer 为空")
	}
	itemID := strings.TrimSpace(opts.ItemID)
	if itemID == "" {
		itemID = "300"
	}
	fields := map[string]string{
		"appkey":  c.appKey,
		"itemid":  itemID,
		"id":      id,
		"referer": referer,
	}
	setIf(fields, "proxy", opts.Proxy)
	setIf(fields, "ua", opts.UA)
	setIf(fields, "apiUrl", opts.APIURL)
	fields["devkey"] = ttFixedDevKey

	env, err := c.postForm("/recognize3", fields, 60)
	if err != nil {
		return dresult.Fail[TTTencentData](1, "请求失败:"+err.Error(), err)
	}
	var payload ttTencentPayload
	_ = json.Unmarshal(env.Data, &payload)
	return mapTT(env, TTTencentData{
		Time:    jsonNumber(env.Time),
		Type:    rawToString(payload.Type),
		Ticket:  payload.Ticket,
		Randstr: payload.Randstr,
		SID:     payload.SID,
	})
}

func rawToString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	s := strings.TrimSpace(string(raw))
	if n := jsonNumber(raw); s != "" && s[0] != '"' && s[0] != '{' && s[0] != '[' {
		if n != 0 || s == "0" {
			return fmt.Sprintf("%d", n)
		}
	}
	s = strings.Trim(s, `"`)
	if s == "null" {
		return ""
	}
	return s
}
