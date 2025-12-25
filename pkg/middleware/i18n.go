package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/common"
	"bk.tencent.com/golang-demo/pkg/i18n"
	"bk.tencent.com/golang-demo/pkg/utils/ginx"
)

// I18n 国际化中间件
func I18n() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从 Cookie 中获取 User Language，如果不存在则使用默认值
		lang := i18n.LangDefault
		if cookie, err := c.Request.Cookie(common.UserLanguageKey); err == nil {
			lang = i18n.GetLangFromCookie(cookie)
		}

		// 在 context 中设置 User Language
		ctx := context.WithValue(c.Request.Context(), common.UserLangCtxKey, lang)
		c.Request = c.Request.WithContext(ctx)
		// 在 gin.Context 中设置 User Language
		ginx.SetLang(c, lang)

		c.Next()
	}
}
