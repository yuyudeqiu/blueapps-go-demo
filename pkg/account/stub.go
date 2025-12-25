package account

import (
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"bk.tencent.com/golang-demo/pkg/common"
)

// StubType 测试用 AuthBackend 类型
type StubType string

const (
	// AllowAllStubType 允许所有用户
	AllowAllStubType StubType = "allow_all"
	// ForbidAllStubType 禁止所有用户
	ForbidAllStubType StubType = "forbid_all"
	// AllowSpecialTokenStubType 允许特定用户
	AllowSpecialTokenStubType StubType = "allow_special_token"
)

// SpecialTokenForTest 允许特定用户凭证（测试用）
const SpecialTokenForTest = "EverythingIsPermitted"

// StubAuthBackend 测试用 AuthBackend
type StubAuthBackend struct {
	stubType StubType
}

// Name 认证后端名称
func (b *StubAuthBackend) Name() string {
	return string(b.stubType)
}

// GetLoginUrl 获取登录地址
func (b *StubAuthBackend) GetLoginUrl(_ string) string {
	return "https://bklogin.example.com/plain/"
}

// GetUserToken 获取用户凭证
func (b *StubAuthBackend) GetUserToken(c *gin.Context) (string, error) {
	token, err := c.Request.Cookie(common.UserTokenKey)
	if err != nil {
		return "", err
	}
	return token.Value, nil
}

// GetUserInfo 获取用户信息
func (b *StubAuthBackend) GetUserInfo(_ *gin.Context, token string) (*UserInfo, error) {
	// 禁止所有用户
	if b.stubType == ForbidAllStubType {
		return nil, errors.New("forbidden")
	}

	userInfo := &UserInfo{ID: "admin", Token: token, AuthSource: b.Name()}
	// 允许所有用户
	if b.stubType == AllowAllStubType {
		userInfo.ID = "anonymous"
		return userInfo, nil
	}
	// 允许特定用户 Token
	if b.stubType == AllowSpecialTokenStubType && token == SpecialTokenForTest {
		return userInfo, nil
	}
	return nil, errors.New("invalid token")
}

var _ AuthBackend = (*StubAuthBackend)(nil)

// NewStubAuthBackend ...
func NewStubAuthBackend(t StubType) AuthBackend {
	return &StubAuthBackend{stubType: t}
}
