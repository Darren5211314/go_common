package phone

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dcodec"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/dresult"
)

const haozhuDefaultAPI = "https://服务器地址/sms"

var httpAPI dhttp.HTTPNS

// haozhuClient 好助平台驱动。
type haozhuClient struct {
	baseURL string
	user    string
	pass    string
	token   string
}

type haozhuLoginResp struct {
	Code  int64  `json:"code"`
	Msg   string `json:"msg"`
	Token string `json:"token"`
}

type haozhuSummaryResp struct {
	Code  int64  `json:"code"`
	Msg   string `json:"msg"`
	Money string `json:"money"`
	Num   int    `json:"num"`
}

type haozhuPhoneResp struct {
	Code        int64  `json:"code"`
	Msg         string `json:"msg"`
	SID         string `json:"sid"`
	ShopName    string `json:"shop_name"`
	CountryName string `json:"country_name"`
	CountryCode string `json:"country_code"`
	CountryQu   string `json:"country_qu"`
	UID         string `json:"uid"`
	Phone       string `json:"phone"`
	SP          string `json:"sp"`
	PhoneGSD    string `json:"phone_gsd"`
}

type haozhuMessageResp struct {
	Code int64  `json:"code"`
	Msg  string `json:"msg"`
	SMS  string `json:"sms"`
	YZM  string `json:"yzm"`
}

type haozhuSimpleResp struct {
	Code int64  `json:"code"`
	Msg  string `json:"msg"`
}

func newHaozhu(user, pass, baseURL string) *haozhuClient {
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		baseURL = haozhuDefaultAPI
	}
	baseURL = strings.TrimRight(baseURL, "/?")
	return &haozhuClient{
		baseURL: baseURL,
		user:    user,
		pass:    pass,
	}
}

func (c *haozhuClient) doGet(params url.Values) (string, error) {
	targetURL := c.baseURL + "?" + params.Encode()
	ret, err := httpAPI.Send("GET", targetURL, dhttp.SendOptions{
		UseProxy: false,
	})
	if err != nil {
		return "", err
	}
	return ret.GetBody(), nil
}

func (c *haozhuClient) Login() dresult.Result[bool] {
	params := url.Values{}
	params.Set("api", "login")
	params.Set("user", c.user)
	params.Set("pass", c.pass)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[bool](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuLoginResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[bool](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[bool](1, resp.Msg)
	}

	c.token = resp.Token
	return dresult.OK(true)
}

func (c *haozhuClient) GetSummary() dresult.Result[*SummaryResp] {
	if c.token == "" {
		return dresult.Fail[*SummaryResp](401, "未登录，请先调用Login()")
	}

	params := url.Values{}
	params.Set("api", "getSummary")
	params.Set("token", c.token)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[*SummaryResp](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuSummaryResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[*SummaryResp](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[*SummaryResp](1, resp.Msg)
	}

	return dresult.OK(&SummaryResp{
		Money: resp.Money,
		Num:   resp.Num,
	})
}

func (c *haozhuClient) GetPhone(sid int, opts GetPhoneOpts) dresult.Result[*PhoneResp] {
	if c.token == "" {
		return dresult.Fail[*PhoneResp](401, "未登录，请先调用Login()")
	}
	if sid <= 0 {
		return dresult.Fail[*PhoneResp](1, "sid无效")
	}
	q := dcodec.NewQuery()
	q.SetDefault("api", "getPhone", "")
	q.SetDefault("token", c.token, "")
	q.SetDefault("sid", sid, 0)
	q.SetDefault("phone", opts.Phone, "")
	q.SetDefault("isp", opts.ISP, 0)
	q.SetDefault("Province", opts.Province, "")
	q.SetDefault("ascription", opts.Ascription, 0)
	q.SetDefault("paragraph", opts.Paragraph, "")
	q.SetDefault("exclude", opts.Exclude, "")
	q.SetDefault("uid", opts.UID, "")
	q.SetDefault("author", opts.Author, "darren5210")

	retTxt, err := c.doGet(q.Values())
	if err != nil {
		return dresult.Fail[*PhoneResp](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuPhoneResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[*PhoneResp](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[*PhoneResp](1, resp.Msg)
	}

	return dresult.OK(&PhoneResp{
		SID:         resp.SID,
		ShopName:    resp.ShopName,
		CountryName: resp.CountryName,
		CountryCode: resp.CountryCode,
		CountryQu:   resp.CountryQu,
		UID:         resp.UID,
		Phone:       resp.Phone,
		SP:          resp.SP,
		PhoneGSD:    resp.PhoneGSD,
	})
}

func (c *haozhuClient) getMessageOnce(sid int, phone string) dresult.Result[*MessageResp] {
	if c.token == "" {
		return dresult.Fail[*MessageResp](401, "未登录，请先调用Login()")
	}
	if sid <= 0 {
		return dresult.Fail[*MessageResp](1, "sid无效")
	}
	if phone == "" {
		return dresult.Fail[*MessageResp](1, "phone不能为空")
	}

	params := url.Values{}
	params.Set("api", "getMessage")
	params.Set("token", c.token)
	params.Set("sid", strconv.Itoa(sid))
	params.Set("phone", phone)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[*MessageResp](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuMessageResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[*MessageResp](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[*MessageResp](1, resp.Msg)
	}

	return dresult.OK(&MessageResp{
		SMS: resp.SMS,
		YZM: resp.YZM,
	})
}

func (c *haozhuClient) CancelRecv(sid int, phone string) dresult.Result[bool] {
	if c.token == "" {
		return dresult.Fail[bool](401, "未登录，请先调用Login()")
	}
	if sid <= 0 {
		return dresult.Fail[bool](1, "sid无效")
	}
	if phone == "" {
		return dresult.Fail[bool](1, "phone不能为空")
	}

	params := url.Values{}
	params.Set("api", "cancelRecv")
	params.Set("token", c.token)
	params.Set("sid", strconv.Itoa(sid))
	params.Set("phone", phone)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[bool](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuSimpleResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[bool](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[bool](1, resp.Msg)
	}
	return dresult.OK(true)
}

func (c *haozhuClient) AddBlacklist(sid int, phone string) dresult.Result[bool] {
	if c.token == "" {
		return dresult.Fail[bool](401, "未登录，请先调用Login()")
	}
	if sid <= 0 {
		return dresult.Fail[bool](1, "sid无效")
	}
	if phone == "" {
		return dresult.Fail[bool](1, "phone不能为空")
	}

	params := url.Values{}
	params.Set("api", "addBlacklist")
	params.Set("token", c.token)
	params.Set("sid", strconv.Itoa(sid))
	params.Set("phone", phone)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[bool](1, "请求失败:"+err.Error(), err)
	}

	var resp haozhuSimpleResp
	if err := json.Unmarshal([]byte(retTxt), &resp); err != nil {
		return dresult.Fail[bool](1, "响应解析失败:"+err.Error(), err)
	}
	if resp.Code != 0 {
		return dresult.Fail[bool](1, resp.Msg)
	}
	return dresult.OK(true)
}

// GetToken 返回当前登录 token；未登录为空串。
func (c *haozhuClient) GetToken() string {
	return c.token
}
