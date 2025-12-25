package middleware

import (
	"context"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/account"
	"bk.tencent.com/golang-demo/pkg/common"
	log "bk.tencent.com/golang-demo/pkg/logging"
	"bk.tencent.com/golang-demo/pkg/utils/ginx"
)

// UserAuth 进行用户身份认证，并将用户信息注入到 context 中
func UserAuth(authBackends []account.AuthBackend) gin.HandlerFunc {
	// 如果没有提供 AuthBackend，则直接返回 401 并提示需要配置 AuthBackend
	if len(authBackends) == 0 {
		return func(c *gin.Context) {
			c.String(http.StatusUnauthorized, "Auth backend required!")
			c.Abort()
		}
	}

	return func(c *gin.Context) {
		ctx := c.Request.Context()
		session := sessions.Default(c)

		var err error
		var userToken string
		var userInfo *account.UserInfo

		// 逐个 AuthBackend 尝试获取用户信息
		for _, backend := range authBackends {
			userToken, err = backend.GetUserToken(c)
			// 没有获取到用户凭证信息 -> 401 -> 让用户通过页面登录
			if err != nil {
				log.Infof(ctx, "backend %s get user token failed: %v", backend.Name(), err)
				continue
			}

			// 用户凭证信息与 Session 中的一致 -> 直接通过
			if userToken == session.Get(common.UserTokenKey) {
				setUserIDInContext(c, session.Get(common.UserIDKey).(string))
				c.Next()
				return
			}

			// 尝试获取用户信息
			userInfo, err = backend.GetUserInfo(c, userToken)
			if err != nil {
				log.Infof(ctx, "backend %s get user info failed: %v", backend.Name(), err)
				continue
			}
			// 任意 AuthBackend 获取到用户信息 -> 不再继续尝试
			break
		}

		// 没有获取到用户凭证信息 -> 401 -> 让用户通过页面登录
		if userToken == "" || userInfo == nil || userInfo.ID == "" {
			// 最后一个 AuthBackend 来提供登录重定向链接
			backend := authBackends[len(authBackends)-1]
			// 重定向到登录页面
			redirectToLoginPage(c, backend)
			return
		}

		// 获取到用户凭证信息 -> 设置 context & session -> 通过
		setUserIDInContext(c, userInfo.ID)
		session.Set(common.UserIDKey, userInfo.ID)
		session.Set(common.UserTokenKey, userInfo.Token)
		session.Set(common.UserAuthSourceKey, userInfo.AuthSource)
		_ = session.Save()
		c.Next()
	}
}

// 重定向到登录页面
func redirectToLoginPage(c *gin.Context, backend account.AuthBackend) {
	ginH := gin.H{
		"authType": backend.Name(),
		"loginUrl": backend.GetLoginUrl(c.Request.Referer()),
		"lang":     ginx.GetLang(c),
	}

	c.HTML(http.StatusUnauthorized, "401.html", ginH)
	c.Abort()
}

// 在 Context 中设置用户信息
func setUserIDInContext(c *gin.Context, userID string) {
	ctx := c.Request.Context()
	// 在 context 中设置 UserID
	c.Request = c.Request.WithContext(
		context.WithValue(ctx, common.UserIDCtxKey, userID),
	)
	// 在 gin.Context 中设置 UserID
	ginx.SetUserID(c, userID)
}
