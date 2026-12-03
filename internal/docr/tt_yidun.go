package docr

import (
	"encoding/json"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// TTYidunOpts 易盾识别参数。
type TTYidunOpts struct {
	ID      string // 易盾 id，必填
	Referer string // 抓包 referer，必填（不是当前页地址）
	ItemID  string // 空则 500
	Proxy   string
}

// TTYidunData 易盾识别结果；validate 可能需调用方自行 urlencode。
type TTYidunData struct {
	Time int64           `json:"Time"`
	Data json.RawMessage `json:"Data"`
}

// Yidun 提交易盾识别（同步，超时 60 秒）。
func (c *TTClient) Yidun(opts TTYidunOpts) dresult.Result[TTYidunData] {
	id := strings.TrimSpace(opts.ID)
	referer := strings.TrimSpace(opts.Referer)
	if id == "" {
		return dresult.Fail[TTYidunData](1, "ID 为空")
	}
	if referer == "" {
		return dresult.Fail[TTYidunData](1, "Referer 为空")
	}
	itemID := strings.TrimSpace(opts.ItemID)
	if itemID == "" {
		itemID = "500"
	}
	fields := map[string]string{
		"appkey":  c.appKey,
		"id":      id,
		"referer": referer,
		"itemid":  itemID,
	}
	setIf(fields, "proxy", opts.Proxy)
	fields["devkey"] = ttFixedDevKey

	env, err := c.postForm("/recognize2", fields, 60)
	if err != nil {
		return dresult.Fail[TTYidunData](1, "请求失败:"+err.Error(), err)
	}
	return mapTT(env, TTYidunData{
		Time: jsonNumber(env.Time),
		Data: env.Data,
	})
}
