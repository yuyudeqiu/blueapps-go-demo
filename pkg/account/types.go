package account

import "github.com/gin-gonic/gin"

const (
	// 认证后端名称
	bkTicketAuthBackendName = "BkTicket"
	bkTokenAuthBackendName  = "BkToken"
	taihuAuthBackendName    = "Taihu"
)

// UserInfo 用户信息
type UserInfo struct {
	ID         string
	Token      string
	AuthSource string
}

// AuthBackend 认证后端
type AuthBackend interface {
	// Name 获取认证后端名称
	Name() string
	// GetLoginUrl 获取登录地址，callbackUrl 为当前请求的地址，用于登录成功后跳转
	GetLoginUrl(callbackUrl string) string
	// GetUserToken 获取用户凭证
	GetUserToken(c *gin.Context) (string, error)
	// GetUserInfo 获取用户信息
	GetUserInfo(c *gin.Context, token string) (*UserInfo, error)
}
