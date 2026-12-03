package dnetwork

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// Config 网络验证客户端配置（兼容后台导出的 JSON）。
type Config struct {
	ServerURL    string `json:"serverUrl"`
	AppKey       string `json:"appKey"`
	CryptoType   string `json:"CryptoType"` // plain|aes|sm4|rsa
	CryptoKeySm4 string `json:"CryptoKeySm4"`
	CryptoIvSm4  string `json:"CryptoIvSm4"`
	CryptoKeyAes string `json:"CryptoKeyAes"`
	CryptoIvAes  string `json:"CryptoIvAes"`
	CryptoKeyRsa string `json:"CryptoKeyRsa"` // 客户端公钥 PEM
	TimeoutSec   int    `json:"timeoutSec"`
	AppVer       string `json:"appVer"`
	VersionCode  int    `json:"versionCode"`
}

type resolvedCrypto struct {
	mode   string
	key    string
	secret string // aes/sm4 的 IV；rsa 不用
}

func (c Config) resolveCrypto() (resolvedCrypto, error) {
	mode := strings.ToLower(strings.TrimSpace(c.CryptoType))
	if mode == "" {
		mode = "plain"
	}
	switch mode {
	case "plain":
		return resolvedCrypto{mode: mode}, nil
	case "sm4":
		if strings.TrimSpace(c.CryptoKeySm4) == "" {
			return resolvedCrypto{}, errors.New("缺少 CryptoKeySm4")
		}
		return resolvedCrypto{mode: mode, key: c.CryptoKeySm4, secret: c.CryptoIvSm4}, nil
	case "aes":
		if strings.TrimSpace(c.CryptoKeyAes) == "" {
			return resolvedCrypto{}, errors.New("缺少 CryptoKeyAes")
		}
		return resolvedCrypto{mode: mode, key: c.CryptoKeyAes, secret: c.CryptoIvAes}, nil
	case "rsa":
		if strings.TrimSpace(c.CryptoKeyRsa) == "" {
			return resolvedCrypto{}, errors.New("缺少 CryptoKeyRsa 公钥")
		}
		return resolvedCrypto{mode: mode, key: c.CryptoKeyRsa}, nil
	default:
		return resolvedCrypto{}, errors.New("不支持的 CryptoType: " + c.CryptoType)
	}
}

func (c Config) resolveEndpoint() (endpoint string, appKey string, err error) {
	raw := strings.TrimSpace(c.ServerURL)
	appKey = strings.TrimSpace(c.AppKey)
	if raw == "" {
		return "", "", errors.New("缺少 serverUrl")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", err
	}
	if q := u.Query().Get("appKey"); q != "" && appKey == "" {
		appKey = q
	}
	if q := u.Query().Get("AppKey"); q != "" && appKey == "" {
		appKey = q
	}
	if appKey == "" {
		return "", "", errors.New("缺少 appKey")
	}
	q := u.Query()
	q.Set("appKey", appKey)
	u.RawQuery = q.Encode()
	if u.Path == "" || u.Path == "/" {
		u.Path = "/api/client"
	}
	return u.String(), appKey, nil
}

// ParseConfigJSON 解析配置 JSON。
func ParseConfigJSON(raw []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
