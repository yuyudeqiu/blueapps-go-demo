package account

import (
	"fmt"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"github.com/spf13/cast"

	"bk.tencent.com/golang-demo/pkg/config"
	slogresty "bk.tencent.com/golang-demo/pkg/logging/slog-resty"
)

// BkTicketAuthBackend 用于上云版本的用户登录 & 信息获取
type BkTicketAuthBackend struct{}

// Name 认证后端名称
func (b *BkTicketAuthBackend) Name() string {
	return bkTicketAuthBackendName
}

// GetLoginUrl 获取登录地址
func (b *BkTicketAuthBackend) GetLoginUrl(callbackUrl string) string {
	loginUrl := fmt.Sprintf("%s/plain/", config.G.Platform.BkPlatUrl.BkLogin)
	if callbackUrl != "" {
		loginUrl += fmt.Sprintf("?c_url=%s", url.QueryEscape(callbackUrl))
	}
	return loginUrl
}

// GetUserToken 获取用户凭证
func (b *BkTicketAuthBackend) GetUserToken(c *gin.Context) (string, error) {
	token, err := c.Request.Cookie("bk_ticket")
	if err != nil {
		return "", err
	}
	return token.Value, nil
}

// GetUserInfo 获取用户信息
func (b *BkTicketAuthBackend) GetUserInfo(c *gin.Context, token string) (*UserInfo, error) {
	getUserInfoUrl := fmt.Sprintf("%s/user/get_info/", config.G.Platform.BkPlatUrl.BkLogin)

	client := resty.New().SetLogger(slogresty.New(c.Request.Context())).SetTimeout(10 * time.Second)

	respData := map[string]any{}
	_, err := client.R().
		SetQueryParams(map[string]string{"bk_ticket": token}).
		ForceContentType("application/json").
		SetResult(&respData).
		Get(getUserInfoUrl)
	if err != nil {
		return nil, err
	}

	if retCode, cErr := cast.ToIntE(respData["ret"]); cErr != nil {
		return nil, errors.Errorf("get user info api %s return code isn't integer", getUserInfoUrl)
	} else if retCode != 0 {
		return nil, errors.Errorf("failed to get user info from %s, message: %s", getUserInfoUrl, respData["msg"])
	}

	data, ok := respData["data"].(map[string]any)
	if !ok {
		return nil, errors.Errorf("failed to get user info from %s, response data not json format", getUserInfoUrl)
	}
	return &UserInfo{ID: data["username"].(string), Token: token, AuthSource: b.Name()}, nil
}

var _ AuthBackend = (*BkTicketAuthBackend)(nil)

// NewBkTicketAuthBackend ...
func NewBkTicketAuthBackend() AuthBackend {
	return &BkTicketAuthBackend{}
}
