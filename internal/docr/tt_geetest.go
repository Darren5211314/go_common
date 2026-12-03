package docr

import (
	"encoding/json"
	"strings"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// TTGeetestOpts 极验识别参数。
type TTGeetestOpts struct {
	GT           string        // 三代 gt / 四代 captcha_id，必填
	Challenge    string        // 三代必填且一次性；四代留空
	ItemID       string        // 项目类型，必填
	Referer      string        // 可选
	Proxy        string        // 打码机出口代理（表单字段，非本机代理）
	SDK          string        // 可选
	Given        string        // 可选
	Host         string        // 可选
	UserAgent    string        // 可选，对应 userAgent
	PollInterval time.Duration // 轮询间隔；空=2s，下限 1s
	MaxWait      time.Duration // 最长等待；空=60s
}

// TTGeetestData 极验识别结果；Data 因三代/四代结构不同保持原始 JSON。
type TTGeetestData struct {
	ResultID string          `json:"ResultID"`
	Time     int64           `json:"Time"`
	Data     json.RawMessage `json:"Data"`
}

// Geetest 提交极验任务并轮询结果。
func (c *TTClient) Geetest(opts TTGeetestOpts) dresult.Result[TTGeetestData] {
	gt := strings.TrimSpace(opts.GT)
	itemID := strings.TrimSpace(opts.ItemID)
	if gt == "" {
		return dresult.Fail[TTGeetestData](1, "GT 为空")
	}
	if itemID == "" {
		return dresult.Fail[TTGeetestData](1, "ItemID 为空")
	}

	fields := map[string]string{
		"appkey": c.appKey,
		"gt":     gt,
		"itemid": itemID,
	}
	setIf(fields, "challenge", opts.Challenge)
	setIf(fields, "referer", opts.Referer)
	setIf(fields, "proxy", opts.Proxy)
	fields["devkey"] = ttFixedDevKey
	setIf(fields, "sdk", opts.SDK)
	setIf(fields, "given", opts.Given)
	setIf(fields, "host", opts.Host)
	setIf(fields, "userAgent", opts.UserAgent)

	env, err := c.postForm("/recognize", fields, 30)
	if err != nil {
		return dresult.Fail[TTGeetestData](1, "请求失败:"+err.Error(), err)
	}
	if envStatus(env) != ttStatusOK {
		return mapTT(env, TTGeetestData{})
	}
	resultID := strings.TrimSpace(env.ResultID)
	if resultID == "" {
		return dresult.Fail[TTGeetestData](1, "未返回 resultid")
	}

	interval := clampPollInterval(opts.PollInterval)
	deadline := time.Now().Add(clampMaxWait(opts.MaxWait))
	for {
		if time.Now().After(deadline) {
			return dresult.Fail[TTGeetestData](1, "识别超时")
		}
		time.Sleep(interval)
		c.waitRate("results")

		qenv, qerr := c.postForm("/results", map[string]string{
			"appkey":   c.appKey,
			"resultid": resultID,
		}, 30)
		if qerr != nil {
			continue
		}
		status := envStatus(qenv)
		if status == ttStatusOK {
			return dresult.OK(TTGeetestData{
				ResultID: resultID,
				Time:     jsonNumber(qenv.Time),
				Data:     qenv.Data,
			})
		}
		if time.Now().Add(interval).After(deadline) {
			msg := strings.TrimSpace(qenv.Msg)
			if msg == "" {
				msg = "识别超时"
			}
			return dresult.Fail[TTGeetestData](status, msg)
		}
	}
}
