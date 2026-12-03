package dnetwork

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"strings"
	"sync"
	"time"

	"gitee.com/darren8/go-private-modules/internal/ddevice"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// Client 网络验证客户端。
type Client struct {
	endpoint   string
	appKey     string
	crypto     resolvedCrypto
	timeoutSec int
	appVer     string
	versionCode int

	mu      sync.Mutex
	token   string
	fpParts []string

	hbMu     sync.Mutex
	hbCancel context.CancelFunc
}

// New 按配置创建客户端。
func New(cfg Config) (*Client, error) {
	ep, appKey, err := cfg.resolveEndpoint()
	if err != nil {
		return nil, err
	}
	crypto, err := cfg.resolveCrypto()
	if err != nil {
		return nil, err
	}
	timeout := cfg.TimeoutSec
	if timeout <= 0 {
		timeout = 15
	}
	return &Client{
		endpoint:    ep,
		appKey:      appKey,
		crypto:      crypto,
		timeoutSec:  timeout,
		appVer:      strings.TrimSpace(cfg.AppVer),
		versionCode: cfg.VersionCode,
		fpParts:     nil, // nil → Device 默认四字段
	}, nil
}

// NewFromJSON 从 JSON 配置创建客户端。
func NewFromJSON(raw []byte) (*Client, error) {
	cfg, err := ParseConfigJSON(raw)
	if err != nil {
		return nil, err
	}
	return New(cfg)
}

// Token 当前通讯令牌。
func (c *Client) Token() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

// SetToken 手动设置 Token。
func (c *Client) SetToken(token string) {
	c.mu.Lock()
	c.token = strings.TrimSpace(token)
	c.mu.Unlock()
}

// SetFingerprintParts 设置登录绑定码参与字段；空则恢复 Device 默认。
func (c *Client) SetFingerprintParts(parts ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(parts) == 0 {
		c.fpParts = nil
		return
	}
	c.fpParts = append([]string(nil), parts...)
}

// DeviceID 按当前指纹 parts 生成绑定码。
func (c *Client) DeviceID() string {
	c.mu.Lock()
	parts := append([]string(nil), c.fpParts...)
	c.mu.Unlock()
	if len(parts) == 0 {
		return ddevice.Fingerprint()
	}
	return ddevice.Fingerprint(parts...)
}

type protocolResp struct {
	Data   json.RawMessage `json:"Data"`
	Time   int64           `json:"Time"`
	Status int64           `json:"Status"`
	Msg    string          `json:"Msg"`
}

// Call 调用指定 Action；params 为业务字段（不含 Action/Time/Status）。
func (c *Client) Call(action string, params map[string]any) dresult.Result[json.RawMessage] {
	action = strings.TrimSpace(action)
	if action == "" {
		return dresult.Fail[json.RawMessage](1, "缺少 Action")
	}
	if params == nil {
		params = map[string]any{}
	}
	echo := int64(10001 + rand.Intn(900000))
	body := map[string]any{
		"Action": action,
		"Time":   time.Now().Unix(),
		"Status": echo,
	}
	for k, v := range params {
		if k == "Action" || k == "Time" || k == "Status" {
			continue
		}
		body[k] = v
	}
	plain, err := json.Marshal(body)
	if err != nil {
		return dresult.Fail[json.RawMessage](1, err.Error(), err)
	}
	payload, err := encryptBody(c.crypto.mode, plain, c.crypto.key, c.crypto.secret)
	if err != nil {
		return dresult.Fail[json.RawMessage](1, "加密失败: "+err.Error(), err)
	}

	headers := map[string]string{
		"Content-Type": "application/json; charset=utf-8",
	}
	if action != "GetToken" {
		tok := c.Token()
		if tok != "" {
			headers["Token"] = tok
		}
	}

	resp, err := dhttp.HTTPNS{}.Send("POST", c.endpoint, dhttp.SendOptions{
		Data:      payload,
		Headers:   headers,
		Timeout:   c.timeoutSec,
		MaxRetries: 2,
		ProxyMode: dhttp.ProxyDirect,
	})
	if err != nil {
		return dresult.Fail[json.RawMessage](1, err.Error(), err)
	}
	raw := []byte(resp.GetBody())
	plainResp, err := decryptBody(c.crypto.mode, raw, c.crypto.key, c.crypto.secret)
	if err != nil {
		return dresult.Fail[json.RawMessage](1, "解密失败: "+err.Error(), err)
	}
	var pr protocolResp
	if err := json.Unmarshal(plainResp, &pr); err != nil {
		return dresult.Fail[json.RawMessage](1, "响应解析失败: "+err.Error(), err)
	}
	if pr.Status == echo {
		return dresult.OK(pr.Data)
	}
	code := int(pr.Status)
	msg := pr.Msg
	if msg == "" {
		msg = "请求失败"
	}
	if code == dresult.CodeOK {
		code = 1
	}
	return dresult.FailData(code, msg, pr.Data)
}

// callInto 将 Data 解到 T。
func callInto[T any](c *Client, action string, params map[string]any) dresult.Result[T] {
	r := c.Call(action, params)
	if !r.IsOK() {
		var zero T
		return dresult.FailData(r.Code, r.Msg, zero, r.Err())
	}
	var out T
	if len(r.Data) == 0 || string(r.Data) == "null" {
		return dresult.OK(out)
	}
	if err := json.Unmarshal(r.Data, &out); err != nil {
		return dresult.Fail[T](1, "Data 解析失败: "+err.Error(), err)
	}
	return dresult.OK(out)
}

// EnsureToken 无 Token 时自动 GetToken。
func (c *Client) EnsureToken() dresult.Result[string] {
	if tok := c.Token(); tok != "" {
		return dresult.OK(tok)
	}
	r := c.GetToken()
	if !r.IsOK() {
		return dresult.Fail[string](r.Code, r.Msg, r.Err())
	}
	return dresult.OK(c.Token())
}

// StartHeartbeat 后台心跳；间隔优先用 next 秒，否则 40 秒，下限 30。
func (c *Client) StartHeartbeat(ctx context.Context) {
	c.hbMu.Lock()
	if c.hbCancel != nil {
		c.hbCancel()
	}
	hbCtx, cancel := context.WithCancel(ctx)
	c.hbCancel = cancel
	c.hbMu.Unlock()

	go func() {
		interval := 40 * time.Second
		timer := time.NewTimer(interval)
		defer timer.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-timer.C:
				r := c.HeartBeat()
				if !r.IsOK() {
					if r.Code == 201 {
						c.StopHeartbeat()
						return
					}
					timer.Reset(interval)
					continue
				}
				next := interval
				if r.Data.NextInterval > 0 {
					sec := r.Data.NextInterval
					if sec < 30 {
						sec = 30
					}
					next = time.Duration(sec) * time.Second
				}
				interval = next
				timer.Reset(interval)
			}
		}
	}()
}

// StopHeartbeat 停止后台心跳。
func (c *Client) StopHeartbeat() {
	c.hbMu.Lock()
	if c.hbCancel != nil {
		c.hbCancel()
		c.hbCancel = nil
	}
	c.hbMu.Unlock()
}

func (c *Client) ensureTokenOK() error {
	r := c.EnsureToken()
	if !r.IsOK() {
		return errors.New(r.Msg)
	}
	return nil
}

func (c *Client) fillDeviceFields(params map[string]any, withSnapshot bool) {
	if params == nil {
		return
	}
	needID := strings.TrimSpace(asString(params["DeviceID"])) == ""
	needSnap := withSnapshot && (asString(params["OsVersion"]) == "" ||
		asString(params["GpuModel"]) == "" ||
		asString(params["CpuModel"]) == "" ||
		asString(params["DiskId"]) == "")

	var info *ddevice.Info
	if needID || needSnap {
		cr := ddevice.CollectCached()
		if cr.IsOK() {
			info = cr.Data
		}
	}
	if needID {
		c.mu.Lock()
		parts := append([]string(nil), c.fpParts...)
		c.mu.Unlock()
		if info != nil {
			if len(parts) == 0 {
				params["DeviceID"] = ddevice.FingerprintFrom(info)
			} else {
				params["DeviceID"] = ddevice.FingerprintFrom(info, parts...)
			}
		} else {
			params["DeviceID"] = c.DeviceID()
		}
	}
	if withSnapshot && info != nil {
		if asString(params["OsVersion"]) == "" && info.OsVersion != "" {
			params["OsVersion"] = info.OsVersion
		}
		if asString(params["GpuModel"]) == "" && info.GpuModel != "" {
			params["GpuModel"] = info.GpuModel
		}
		if asString(params["CpuModel"]) == "" && info.CpuModel != "" {
			params["CpuModel"] = info.CpuModel
		}
		if asString(params["DiskId"]) == "" && info.DiskId != "" {
			params["DiskId"] = info.DiskId
		}
	}
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func structToMap(v any) map[string]any {
	if v == nil {
		return map[string]any{}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return map[string]any{}
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return map[string]any{}
	}
	// 去掉空串，避免覆盖服务端可选逻辑；设备填充前再补
	out := map[string]any{}
	for k, val := range m {
		if s, ok := val.(string); ok && s == "" {
			continue
		}
		out[k] = val
	}
	return out
}
