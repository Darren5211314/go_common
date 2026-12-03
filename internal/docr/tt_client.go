package docr

import (
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dresult"
)

const (
	ttDefaultBaseURL = "http://api.ttocr.com/api"
	ttFixedDevKey    = "c53fe00b54ddd96012f935925e8f0439"
	ttMinInterval    = time.Second
	ttStatusOK       = 1
)

var httpAPI dhttp.HTTPNS

// TTConfig 套套客户端配置。
type TTConfig struct {
	AppKey  string // 必填，个人中心用户密钥
	BaseURL string // 空则 http://api.ttocr.com/api
}

// TTClient 套套打码客户端。
type TTClient struct {
	appKey  string
	baseURL string

	mu          sync.Mutex
	lastPoints  time.Time
	lastResults time.Time
}

type ttEnvelope struct {
	Status   json.RawMessage `json:"status"`
	Msg      string          `json:"msg"`
	Points   json.RawMessage `json:"points"`
	ResultID string          `json:"resultid"`
	Time     json.RawMessage `json:"time"`
	Data     json.RawMessage `json:"data"`
}

// NewTT 创建套套客户端；AppKey 为空则失败。
func NewTT(cfg TTConfig) (*TTClient, error) {
	appKey := strings.TrimSpace(cfg.AppKey)
	if appKey == "" {
		return nil, errors.New("AppKey 为空")
	}
	base := strings.TrimSpace(cfg.BaseURL)
	if base == "" {
		base = ttDefaultBaseURL
	}
	base = strings.TrimRight(base, "/")
	return &TTClient{
		appKey:  appKey,
		baseURL: base,
	}, nil
}

func (c *TTClient) waitRate(kind string) {
	c.mu.Lock()
	var last time.Time
	if kind == "results" {
		last = c.lastResults
	} else {
		last = c.lastPoints
	}
	wait := time.Duration(0)
	if !last.IsZero() {
		wait = ttMinInterval - time.Since(last)
	}
	c.mu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
	c.mu.Lock()
	now := time.Now()
	if kind == "results" {
		c.lastResults = now
	} else {
		c.lastPoints = now
	}
	c.mu.Unlock()
}

func (c *TTClient) get(path string, query url.Values, timeoutSec int) (ttEnvelope, error) {
	target := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		target += "?" + encoded
	}
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	ret, err := httpAPI.Send("GET", target, dhttp.SendOptions{
		UseProxy:   false,
		MaxRetries: 1,
		Timeout:    timeoutSec,
	})
	if err != nil {
		return ttEnvelope{}, err
	}
	return parseEnvelope(ret.GetBody())
}

func (c *TTClient) postForm(path string, fields map[string]string, timeoutSec int) (ttEnvelope, error) {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
	ret, err := httpAPI.Send("POST", c.baseURL+path, dhttp.SendOptions{
		Data:       fields,
		UseProxy:   false,
		MaxRetries: 1,
		Timeout:    timeoutSec,
	})
	if err != nil {
		return ttEnvelope{}, err
	}
	return parseEnvelope(ret.GetBody())
}

func parseEnvelope(body string) (ttEnvelope, error) {
	var env ttEnvelope
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		return ttEnvelope{}, err
	}
	return env, nil
}

func jsonNumber(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	s := strings.TrimSpace(string(raw))
	s = strings.Trim(s, `"`)
	if s == "" || s == "null" {
		return 0
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(n)
}

func envStatus(env ttEnvelope) int {
	return int(jsonNumber(env.Status))
}

func mapTT[T any](env ttEnvelope, data T) dresult.Result[T] {
	status := envStatus(env)
	if status == ttStatusOK {
		return dresult.OK(data)
	}
	msg := strings.TrimSpace(env.Msg)
	if msg == "" {
		msg = "识别失败"
	}
	return dresult.Fail[T](status, msg)
}

func setIf(fields map[string]string, key, value string) {
	if v := strings.TrimSpace(value); v != "" {
		fields[key] = v
	}
}

func clampPollInterval(d time.Duration) time.Duration {
	if d <= 0 {
		return 2 * time.Second
	}
	if d < time.Second {
		return time.Second
	}
	return d
}

func clampMaxWait(d time.Duration) time.Duration {
	if d <= 0 {
		return 60 * time.Second
	}
	return d
}
