package phone

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// Platform 接码平台标识。
type Platform string

const (
	// PlatformHaozhu 好助短信平台。
	PlatformHaozhu Platform = "haozhu"
)

// Config 初始化配置。
type Config struct {
	Platform Platform // 空则默认 haozhu
	User     string   // 接码平台账号
	Pass     string   // 接码平台密码
	BaseURL  string   // 空则用平台默认地址
}

// SummaryResp 余额摘要。
type SummaryResp struct {
	Money string `json:"money"` // 账户余额
	Num   int    `json:"num"`   // 最大区号数量
}

// GetPhoneOpts 获取手机号可选筛选；零值/空串表示不传。
// 指定已有号码再收信时填 Phone 即可。
type GetPhoneOpts struct {
	Phone      string // 指定号码；非空则按该号占号
	ISP        int    // 运营商；0=不限
	Province   string // 省份代码，如 "44"=广东
	Ascription int    // 1=只虚拟 2=只实物；0=不限
	Paragraph  string // 指定号段，多个用 |
	Exclude    string // 排除号段，多个用 |
	UID        string // 对接码
	Author     string // 开发者账号；空则平台默认
}

// PhoneResp 获取手机号成功返回。
type PhoneResp struct {
	SID         string `json:"sid"`          // 项目ID
	ShopName    string `json:"shop_name"`    // 项目/商户名称
	CountryName string `json:"country_name"` // 国家名称
	CountryCode string `json:"country_code"` // 国家代码
	CountryQu   string `json:"country_qu"`   // 国家区号
	UID         string `json:"uid"`          // 对接码
	Phone       string `json:"phone"`        // 号码
	SP          string `json:"sp"`           // 运营商
	PhoneGSD    string `json:"phone_gsd"`    // 归属地
}

// MessageResp 验证码结果。
type MessageResp struct {
	SMS string `json:"sms"` // 完整短信
	YZM string `json:"yzm"` // 数字验证码
}

// MessageWaitOpts 取验证码轮询参数。
type MessageWaitOpts struct {
	MaxTries    int                   // 最大轮询次数；<=0 默认 20
	IntervalSec int                   // 轮询间隔秒；<=0 默认 3
	OnProgress  func(MessageProgress) // 每次轮询进度回调；可 nil
}

// MessageProgress 轮询进度（供回调）。
type MessageProgress struct {
	Attempt  int    // 当前第几次（从 1 起）
	MaxTries int    // 本次轮询的最大尝试次数
	Status   string // waiting | success | fail
	Msg      string // 当前状态说明文案
	Code     int    // 平台返回码（或内部约定码）
	SMS      string // 已收到的完整短信；未收到为空
	YZM      string // 已解析的数字验证码；未收到为空
}

// provider 平台驱动（单次取码，不含轮询）。
type provider interface {
	Login() dresult.Result[bool]
	GetSummary() dresult.Result[*SummaryResp]
	GetPhone(sid int, opts GetPhoneOpts) dresult.Result[*PhoneResp]
	getMessageOnce(sid int, phone string) dresult.Result[*MessageResp]
	CancelRecv(sid int, phone string) dresult.Result[bool]
	AddBlacklist(sid int, phone string) dresult.Result[bool]
	GetToken() string
}

// Client 统一接码客户端。
type Client struct {
	p provider
}

// New 按配置创建客户端；不自动登录。
func New(cfg Config) (*Client, error) {
	cfg.User = strings.TrimSpace(cfg.User)
	cfg.Pass = strings.TrimSpace(cfg.Pass)
	if cfg.User == "" || cfg.Pass == "" {
		return nil, errors.New("账号或密码为空")
	}
	plat := cfg.Platform
	if plat == "" {
		plat = PlatformHaozhu
	}
	switch plat {
	case PlatformHaozhu:
		return &Client{p: newHaozhu(cfg.User, cfg.Pass, cfg.BaseURL)}, nil
	default:
		return nil, fmt.Errorf("未知接码平台: %s", plat)
	}
}

// Login 登录，成功后 token 保存在平台驱动内部。
func (c *Client) Login() dresult.Result[bool] {
	return c.p.Login()
}

// GetSummary 查询余额。
func (c *Client) GetSummary() dresult.Result[*SummaryResp] {
	return c.p.GetSummary()
}

// GetPhone 获取手机号（或指定号码占号）。
func (c *Client) GetPhone(sid int, opts GetPhoneOpts) dresult.Result[*PhoneResp] {
	return c.p.GetPhone(sid, opts)
}

// CancelRecv 释放指定手机号。
func (c *Client) CancelRecv(sid int, phone string) dresult.Result[bool] {
	return c.p.CancelRecv(sid, phone)
}

// AddBlacklist 拉黑指定手机号。
func (c *Client) AddBlacklist(sid int, phone string) dresult.Result[bool] {
	return c.p.AddBlacklist(sid, phone)
}

// GetToken 返回当前登录 token；未登录为空串。
func (c *Client) GetToken() string {
	return c.p.GetToken()
}

// GetMessage 轮询获取验证码。MaxTries 默认 20，IntervalSec 默认 3。
func (c *Client) GetMessage(sid int, phone string, opts MessageWaitOpts) dresult.Result[*MessageResp] {
	maxTries := opts.MaxTries
	if maxTries <= 0 {
		maxTries = 20
	}
	interval := opts.IntervalSec
	if interval <= 0 {
		interval = 3
	}

	var last dresult.Result[*MessageResp]
	for i := 1; i <= maxTries; i++ {
		last = c.p.getMessageOnce(sid, phone)
		prog := MessageProgress{
			Attempt:  i,
			MaxTries: maxTries,
			Code:     last.Code,
			Msg:      last.Msg,
		}
		if last.IsOK() && last.Data != nil {
			prog.SMS = last.Data.SMS
			prog.YZM = last.Data.YZM
			if last.Data.YZM != "" || last.Data.SMS != "" {
				prog.Status = "success"
				if opts.OnProgress != nil {
					opts.OnProgress(prog)
				}
				return last
			}
			prog.Status = "waiting"
			prog.Msg = "成功但验证码为空"
		} else {
			prog.Status = "waiting"
			if prog.Msg == "" {
				prog.Msg = "等待验证码"
			}
		}

		if i == maxTries {
			prog.Status = "fail"
			if opts.OnProgress != nil {
				opts.OnProgress(prog)
			}
			break
		}
		if opts.OnProgress != nil {
			opts.OnProgress(prog)
		}
		time.Sleep(time.Duration(interval) * time.Second)
	}

	if last.IsFail() {
		return last
	}
	return dresult.Fail[*MessageResp](1, "获取验证码超时")
}
