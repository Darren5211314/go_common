package dnetwork

import (
	"encoding/json"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// --- 响应 DTO ---

type TokenData struct {
	Token string `json:"Token"`
	IP    string `json:"IP"`
}

type LoginData struct {
	User       string `json:"User"`
	NickName   string `json:"NickName"`
	QQ         string `json:"QQ"`
	Email      string `json:"Email"`
	Points     int64  `json:"Points"`
	ExpireTime int64  `json:"ExpireTime"`
	Token      string `json:"Token"`
}

type RegisterData struct {
	User       string `json:"User"`
	MemberId   int64  `json:"MemberId"`
	Points     int64  `json:"Points"`
	ExpireTime int64  `json:"ExpireTime"`
}

type HeartBeatData struct {
	ServerTime   int64 `json:"ServerTime"`
	Points       int64 `json:"Points"`
	ExpireTime   int64 `json:"ExpireTime"`
	NextInterval int   `json:"NextInterval"`
}

type ServerStatusData struct {
	Ok         bool  `json:"Ok"`
	ServerTime int64 `json:"ServerTime"`
}

type AppInfoData struct {
	AppName             string `json:"AppName"`
	BillingMode         string `json:"BillingMode"`
	BindMode            string `json:"BindMode"`
	RegisterEnabled     string `json:"RegisterEnabled"`
	RegisterGiveTypeId  int64  `json:"RegisterGiveTypeId"`
	MaxOnline           int    `json:"MaxOnline"`
	OnlineOverflow      string `json:"OnlineOverflow"`
	HeartbeatTimeout    int    `json:"HeartbeatTimeout"`
	PacketTimeout       int    `json:"PacketTimeout"`
	RebindInterval      int    `json:"RebindInterval"`
	RebindMaxTimes      int    `json:"RebindMaxTimes"`
	RebindCostPoints    int    `json:"RebindCostPoints"`
	EncryptMode         string `json:"EncryptMode"`
}

type NoticeData struct {
	Notice string `json:"Notice"`
}

type VersionData struct {
	NeedUpdate    bool   `json:"NeedUpdate"`
	Force         bool   `json:"Force"`
	VersionName   string `json:"VersionName"`
	VersionCode   int    `json:"VersionCode"`
	UpdateType    string `json:"UpdateType"`
	DownloadUrl   string `json:"DownloadUrl"`
	UpdateContent string `json:"UpdateContent"`
}

type ExistsData struct {
	Name   string `json:"Name"`
	Exists bool   `json:"Exists"`
}

type UserInfoData struct {
	MemberId     int64  `json:"MemberId"`
	User         string `json:"User"`
	NickName     string `json:"NickName"`
	QQ           string `json:"QQ"`
	Email        string `json:"Email"`
	Points       int64  `json:"Points"`
	ExpireTime   int64  `json:"ExpireTime"`
	BindSign     string `json:"BindSign"`
	MaxOnline    int    `json:"MaxOnline"`
	Status       int    `json:"Status"`
	LoginIP      string `json:"LoginIP"`
	LoginTime    int64  `json:"LoginTime"`
	RegisterTime int64  `json:"RegisterTime"`
}

type VarData struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

type ReducePointsData struct {
	Points int64 `json:"Points"`
	Cost   int64 `json:"Cost"`
}

type UnbindData struct {
	User        string `json:"User"`
	BindSign    string `json:"BindSign"`
	Points      int64  `json:"Points"`
	RemainTimes int    `json:"RemainTimes"`
	CostPoints  int    `json:"CostPoints"`
}

type CardInfoData struct {
	CardKey         string `json:"cardKey"`
	Status          any    `json:"Status"`
	TypeName        string `json:"TypeName"`
	DurationSeconds int64  `json:"DurationSeconds"`
	Points          int64  `json:"Points"`
}

type UseCardData struct {
	User               string `json:"User"`
	AddDurationSeconds int64  `json:"AddDurationSeconds"`
	AddPoints          int64  `json:"AddPoints"`
	Points             int64  `json:"Points"`
	ExpireTime         int64  `json:"ExpireTime"`
}

type RegisterGiveCardData struct {
	Name       string `json:"Name"`
	Points     int64  `json:"Points"`
	ExpireTime int64  `json:"ExpireTime"`
}

type OkData struct {
	Ok bool `json:"ok"`
}

// --- 入参 ---

type LoginOpts struct {
	User        string `json:"User"`
	PassWord    string `json:"PassWord"`
	DeviceID    string `json:"DeviceID,omitempty"`
	AppVer      string `json:"AppVer,omitempty"`
	VersionCode int    `json:"VersionCode,omitempty"`
	OsVersion   string `json:"OsVersion,omitempty"`
	GpuModel    string `json:"GpuModel,omitempty"`
	BoardUuid   string `json:"BoardUuid,omitempty"`
	CpuModel    string `json:"CpuModel,omitempty"`
	CpuUuid     string `json:"CpuUuid,omitempty"`
	DiskId      string `json:"DiskId,omitempty"`
}

type RegisterOpts struct {
	User     string `json:"User"`
	PassWord string `json:"PassWord"`
	DeviceID string `json:"DeviceID,omitempty"`
	QQ       string `json:"QQ,omitempty"`    // 可选，最长 20
	Email    string `json:"Email,omitempty"` // 可选，最长 100
}

type VersionOpts struct {
	Version     string `json:"Version,omitempty"`
	VersionCode int    `json:"VersionCode,omitempty"`
}

type UnbindOpts struct {
	User     string `json:"User"`
	PassWord string `json:"PassWord"`
}

type ReducePointsOpts struct {
	VipNumber int64  `json:"VipNumber"`
	Log       string `json:"Log,omitempty"`
	UniqueStr string `json:"UniqueStr"`
}

type UseCardOpts struct {
	CardKey string `json:"cardKey"`
	User    string `json:"User,omitempty"`
}

type CloudFuncOpts struct {
	Name string `json:"Name"`
	Args any    `json:"Args,omitempty"`
}

type FeedbackOpts struct {
	FeedbackType  string `json:"FeedbackType,omitempty"` // bug / suggestion / other
	Title         string `json:"Title,omitempty"`
	Content       string `json:"Content"`
	Contact       string `json:"Contact,omitempty"` // 未登录必填
	Images        string `json:"Images,omitempty"`
	ClientVersion string `json:"ClientVersion,omitempty"`
	DeviceInfo    string `json:"DeviceInfo,omitempty"`
}

type RegisterGiveCardOpts struct {
	Key string `json:"Key,omitempty"` // 绑定 Key；空则用设备指纹
}

// GetToken 获取通讯令牌。
func (c *Client) GetToken() dresult.Result[TokenData] {
	r := callInto[TokenData](c, "GetToken", nil)
	if r.IsOK() && r.Data.Token != "" {
		c.SetToken(r.Data.Token)
	}
	return r
}

// UserLogin 会员登录；自动 EnsureToken，并默认填充 DeviceID/快照。
func (c *Client) UserLogin(opts LoginOpts) dresult.Result[LoginData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[LoginData](1, err.Error(), err)
	}
	params := structToMap(opts)
	if asString(params["AppVer"]) == "" && c.appVer != "" {
		params["AppVer"] = c.appVer
	}
	if opts.VersionCode == 0 && c.versionCode > 0 {
		params["VersionCode"] = c.versionCode
	}
	c.fillDeviceFields(params, true)
	r := callInto[LoginData](c, "UserLogin", params)
	if r.IsOK() && r.Data.Token != "" {
		c.SetToken(r.Data.Token)
	}
	return r
}

// NewUserInfo 注册。
func (c *Client) NewUserInfo(opts RegisterOpts) dresult.Result[RegisterData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[RegisterData](1, err.Error(), err)
	}
	params := structToMap(opts)
	c.fillDeviceFields(params, false)
	return callInto[RegisterData](c, "NewUserInfo", params)
}

// LogOut 注销。
func (c *Client) LogOut() dresult.Result[OkData] {
	r := callInto[OkData](c, "LogOut", nil)
	if r.IsOK() {
		c.SetToken("")
	}
	return r
}

// HeartBeat 心跳。
func (c *Client) HeartBeat() dresult.Result[HeartBeatData] {
	return callInto[HeartBeatData](c, "HeartBeat", nil)
}

// GetServerStatus 服务器状态。
func (c *Client) GetServerStatus() dresult.Result[ServerStatusData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[ServerStatusData](1, err.Error(), err)
	}
	return callInto[ServerStatusData](c, "GetServerStatus", nil)
}

// GetAppInfo 应用信息。
func (c *Client) GetAppInfo() dresult.Result[AppInfoData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[AppInfoData](1, err.Error(), err)
	}
	return callInto[AppInfoData](c, "GetAppInfo", nil)
}

// GetAppNotice 应用公告。
func (c *Client) GetAppNotice() dresult.Result[NoticeData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[NoticeData](1, err.Error(), err)
	}
	return callInto[NoticeData](c, "GetAppNotice", nil)
}

// GetAppVersion 检测版本。
func (c *Client) GetAppVersion(opts VersionOpts) dresult.Result[VersionData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[VersionData](1, err.Error(), err)
	}
	params := structToMap(opts)
	if opts.VersionCode == 0 && c.versionCode > 0 {
		params["VersionCode"] = c.versionCode
	}
	if asString(params["Version"]) == "" && c.appVer != "" {
		params["Version"] = c.appVer
	}
	return callInto[VersionData](c, "GetAppVersion", params)
}

// GetUserExists 用户是否存在。
func (c *Client) GetUserExists(user string) dresult.Result[ExistsData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[ExistsData](1, err.Error(), err)
	}
	return callInto[ExistsData](c, "GetUserExists", map[string]any{"User": user})
}

// GetUserInfo 获取当前登录会员资料；传 user 时只能查自己。
func (c *Client) GetUserInfo(user string) dresult.Result[UserInfoData] {
	params := map[string]any{}
	if user != "" {
		params["User"] = user
	}
	return callInto[UserInfoData](c, "GetUserInfo", params)
}

// GetAppVar 应用云变量。
func (c *Client) GetAppVar(name string) dresult.Result[VarData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[VarData](1, err.Error(), err)
	}
	return callInto[VarData](c, "GetAppVar", map[string]any{"Name": name})
}

// GetPublicVar 全局云变量。
func (c *Client) GetPublicVar(name string) dresult.Result[VarData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[VarData](1, err.Error(), err)
	}
	return callInto[VarData](c, "GetPublicVar", map[string]any{"Name": name})
}

// SetAppVar 写应用云变量。
func (c *Client) SetAppVar(name, value string) dresult.Result[json.RawMessage] {
	return c.Call("SetAppVar", map[string]any{"Name": name, "Value": value})
}

// CheckAppVar 检查应用云变量是否存在。
func (c *Client) CheckAppVar(name string) dresult.Result[ExistsData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[ExistsData](1, err.Error(), err)
	}
	return callInto[ExistsData](c, "CheckAppVar", map[string]any{"Name": name})
}

// CheckPublicVar 检查全局云变量。
func (c *Client) CheckPublicVar(name string) dresult.Result[ExistsData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[ExistsData](1, err.Error(), err)
	}
	return callInto[ExistsData](c, "CheckPublicVar", map[string]any{"Name": name})
}

// GetUserVar 用户云变量。
func (c *Client) GetUserVar(name string) dresult.Result[VarData] {
	return callInto[VarData](c, "GetUserVar", map[string]any{"Name": name})
}

// SetUserVar 写用户云变量。
func (c *Client) SetUserVar(name, value string) dresult.Result[json.RawMessage] {
	return c.Call("SetUserVar", map[string]any{"Name": name, "Value": value})
}

// DeleteUserVar 删用户云变量。
func (c *Client) DeleteUserVar(name string) dresult.Result[json.RawMessage] {
	return c.Call("DeleteUserVar", map[string]any{"Name": name})
}

// CheckUserVar 检查用户云变量。
func (c *Client) CheckUserVar(name string) dresult.Result[ExistsData] {
	return callInto[ExistsData](c, "CheckUserVar", map[string]any{"Name": name})
}

// CallCloudFunc 调用云函数。
func (c *Client) CallCloudFunc(opts CloudFuncOpts) dresult.Result[json.RawMessage] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[json.RawMessage](1, err.Error(), err)
	}
	return c.Call("CallCloudFunc", structToMap(opts))
}

// UserReduceVipNumber 扣积分。
func (c *Client) UserReduceVipNumber(opts ReducePointsOpts) dresult.Result[ReducePointsData] {
	return callInto[ReducePointsData](c, "UserReduceVipNumber", structToMap(opts))
}

// UserUnbind 解除绑定（需 Token；凭账号密码清空 bind_sign）。
func (c *Client) UserUnbind(opts UnbindOpts) dresult.Result[UnbindData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[UnbindData](1, err.Error(), err)
	}
	return callInto[UnbindData](c, "UserUnbind", structToMap(opts))
}

// GetCardInfo 卡密详情。
func (c *Client) GetCardInfo(cardKey string) dresult.Result[CardInfoData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[CardInfoData](1, err.Error(), err)
	}
	return callInto[CardInfoData](c, "GetCardInfo", map[string]any{"cardKey": cardKey})
}

// UseCard 卡密充值（需 Token；未登录须传 User）。
func (c *Client) UseCard(opts UseCardOpts) dresult.Result[UseCardData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[UseCardData](1, err.Error(), err)
	}
	return callInto[UseCardData](c, "UseCard", structToMap(opts))
}

// GetRegisterGiveCard 领取注册赠送卡密（需 Token；Key 空则用当前设备绑定码）。
func (c *Client) GetRegisterGiveCard(opts RegisterGiveCardOpts) dresult.Result[RegisterGiveCardData] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[RegisterGiveCardData](1, err.Error(), err)
	}
	params := structToMap(opts)
	if asString(params["Key"]) == "" {
		if key := c.DeviceID(); key != "" {
			params["Key"] = key
		}
	}
	return callInto[RegisterGiveCardData](c, "GetRegisterGiveCard", params)
}

// SubmitFeedback 提交反馈。
func (c *Client) SubmitFeedback(opts FeedbackOpts) dresult.Result[json.RawMessage] {
	if err := c.ensureTokenOK(); err != nil {
		return dresult.Fail[json.RawMessage](1, err.Error(), err)
	}
	return c.Call("SubmitFeedback", structToMap(opts))
}

// GetMyFeedback 我的反馈。
func (c *Client) GetMyFeedback() dresult.Result[json.RawMessage] {
	return c.Call("GetMyFeedback", nil)
}
