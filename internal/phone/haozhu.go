package phone

import (
	"net/url"
	"strconv"
	"strings"

	"gitee.com/darren8/go-private-modules/internal/dhttp"
	"gitee.com/darren8/go-private-modules/internal/djson"
	"gitee.com/darren8/go-private-modules/internal/dresult"
)

const haozhuDefaultAPI = "https://服务器地址/sms"

var (
	httpAPI dhttp.HTTPNS
	jsonAPI djson.JSONNS
)

// haozhuClient 好助平台驱动。
type haozhuClient struct {
	baseURL string
	user    string
	pass    string
	token   string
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

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[bool](1, msg)
	}

	c.token = jsonAPI.GetString(retTxt, "token")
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

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[*SummaryResp](1, msg)
	}

	data := &SummaryResp{
		Money: jsonAPI.GetString(retTxt, "money"),
		Num:   int(jsonAPI.GetInt(retTxt, "num")),
	}
	return dresult.OK(data)
}

func (c *haozhuClient) GetPhone(sid int, opts GetPhoneOpts) dresult.Result[*PhoneResp] {
	if c.token == "" {
		return dresult.Fail[*PhoneResp](401, "未登录，请先调用Login()")
	}
	if sid <= 0 {
		return dresult.Fail[*PhoneResp](1, "sid无效")
	}

	params := url.Values{}
	params.Set("api", "getPhone")
	params.Set("token", c.token)
	params.Set("sid", strconv.Itoa(sid))
	if opts.Phone != "" {
		params.Set("phone", opts.Phone)
	}
	if opts.ISP > 0 {
		params.Set("isp", strconv.Itoa(opts.ISP))
	}
	if opts.Province != "" {
		params.Set("Province", opts.Province)
	}
	if opts.Ascription > 0 {
		params.Set("ascription", strconv.Itoa(opts.Ascription))
	}
	if opts.Paragraph != "" {
		params.Set("paragraph", opts.Paragraph)
	}
	if opts.Exclude != "" {
		params.Set("exclude", opts.Exclude)
	}
	if opts.UID != "" {
		params.Set("uid", opts.UID)
	}
	author := opts.Author
	if author == "" {
		author = "darren5210"
	}
	params.Set("author", author)

	retTxt, err := c.doGet(params)
	if err != nil {
		return dresult.Fail[*PhoneResp](1, "请求失败:"+err.Error(), err)
	}

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[*PhoneResp](1, msg)
	}

	data := &PhoneResp{
		SID:         jsonAPI.GetString(retTxt, "sid"),
		ShopName:    jsonAPI.GetString(retTxt, "shop_name"),
		CountryName: jsonAPI.GetString(retTxt, "country_name"),
		CountryCode: jsonAPI.GetString(retTxt, "country_code"),
		CountryQu:   jsonAPI.GetString(retTxt, "country_qu"),
		UID:         jsonAPI.GetString(retTxt, "uid"),
		Phone:       jsonAPI.GetString(retTxt, "phone"),
		SP:          jsonAPI.GetString(retTxt, "sp"),
		PhoneGSD:    jsonAPI.GetString(retTxt, "phone_gsd"),
	}
	return dresult.OK(data)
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

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[*MessageResp](1, msg)
	}

	data := &MessageResp{
		SMS: jsonAPI.GetString(retTxt, "sms"),
		YZM: jsonAPI.GetString(retTxt, "yzm"),
	}
	return dresult.OK(data)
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

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[bool](1, msg)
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

	code := jsonAPI.GetInt(retTxt, "code")
	if code != 0 {
		msg := jsonAPI.GetString(retTxt, "msg")
		return dresult.Fail[bool](1, msg)
	}
	return dresult.OK(true)
}

// GetToken 返回当前登录 token；未登录为空串。
func (c *haozhuClient) GetToken() string {
	return c.token
}
