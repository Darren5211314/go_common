package docr

import (
	"net/url"

	"gitee.com/darren8/go-private-modules/internal/dresult"
)

// TTPointsData 账户剩余点数。
type TTPointsData struct {
	Points int64 `json:"Points"`
}

// Points 查询账户剩余点数（间隔不得低于 1 秒）。
func (c *TTClient) Points() dresult.Result[TTPointsData] {
	c.waitRate("points")
	q := url.Values{}
	q.Set("appkey", c.appKey)
	env, err := c.get("/points", q, 10)
	if err != nil {
		return dresult.Fail[TTPointsData](1, "请求失败:"+err.Error(), err)
	}
	return mapTT(env, TTPointsData{Points: jsonNumber(env.Points)})
}
