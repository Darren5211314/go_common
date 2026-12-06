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
	Referer      string        // 验证码所在页面 URL，必填
	Proxy        string        // 打码机出口代理（表单字段，非本机代理）
	SDK          string        // 特殊版本为 2，默认 1
	MMTKey       string        // 四代定制版 mmt_key
	TSRiskType   string        // 四代定制版，如 iqiyi=slide
	Given        string        // 对接模式：0 按次 / 1 包月，默认 0
	Host         string        // 特殊三级域名（无 scheme/path）
	UserAgent    string        // 可选，对应 userAgent；仅支持安卓 UA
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
	referer := strings.TrimSpace(opts.Referer)
	if gt == "" {
		return dresult.Fail[TTGeetestData](1, "GT 为空")
	}
	if itemID == "" {
		return dresult.Fail[TTGeetestData](1, "ItemID 为空")
	}
	if referer == "" {
		return dresult.Fail[TTGeetestData](1, "Referer 为空")
	}

	fields := map[string]string{
		"appkey":  c.appKey,
		"gt":      gt,
		"itemid":  itemID,
		"referer": referer,
	}
	setIf(fields, "challenge", opts.Challenge)
	setIf(fields, "proxy", opts.Proxy)
	fields["devkey"] = ttFixedDevKey
	setIf(fields, "sdk", opts.SDK)
	setIf(fields, "mmt_key", opts.MMTKey)
	setIf(fields, "ts_risktype", opts.TSRiskType)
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
