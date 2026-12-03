package docr

import (
	"encoding/json"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// TTX82yOpts x82y 滑块识别参数。Referer 与 APIURL 至少填一项。
type TTX82yOpts struct {
	Referer    string // 静态页或 punish 完整链接
	APIURL     string // 动态站业务接口 URL
	Cookie     string // 登录态或 APIURL 模式通常必填
	APIHeaders string // 配合 APIURL 的附加请求头 JSON
	Proxy      string
	UA         string
	ItemID     string // 空则 200
}

// TTX82yData x82y 识别结果；后续请求需携带 Cookie（x5sec=...;）。
type TTX82yData struct {
	Time   int64  `json:"Time"`
	Cookie string `json:"Cookie"`
	Token  string `json:"Token"`
}

type ttX82yPayload struct {
	Cookie string `json:"cookie"`
	Token  string `json:"token"`
}

// X82y 提交 x82y 识别（同步，超时 60 秒）。
func (c *TTClient) X82y(opts TTX82yOpts) dresult.Result[TTX82yData] {
	referer := strings.TrimSpace(opts.Referer)
	apiURL := strings.TrimSpace(opts.APIURL)
	if referer == "" && apiURL == "" {
		return dresult.Fail[TTX82yData](1, "Referer 与 APIURL 至少填一项")
	}
	itemID := strings.TrimSpace(opts.ItemID)
	if itemID == "" {
		itemID = "200"
	}
	fields := map[string]string{
		"appkey": c.appKey,
		"itemid": itemID,
	}
	setIf(fields, "referer", referer)
	setIf(fields, "apiUrl", apiURL)
	setIf(fields, "cookie", opts.Cookie)
	setIf(fields, "apiHeaders", opts.APIHeaders)
	setIf(fields, "proxy", opts.Proxy)
	fields["devkey"] = ttFixedDevKey
	setIf(fields, "ua", opts.UA)

	env, err := c.postForm("/recognize3", fields, 60)
	if err != nil {
		return dresult.Fail[TTX82yData](1, "请求失败:"+err.Error(), err)
	}
	var payload ttX82yPayload
	_ = json.Unmarshal(env.Data, &payload)
	return mapTT(env, TTX82yData{
		Time:   jsonNumber(env.Time),
		Cookie: payload.Cookie,
		Token:  payload.Token,
	})
}
