package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"bk.tencent.com/golang-demo/pkg/common"
	"bk.tencent.com/golang-demo/pkg/i18n"
	"bk.tencent.com/golang-demo/pkg/middleware"
	"bk.tencent.com/golang-demo/pkg/utils/ginx"
)

func TestI18nMiddlewareDefault(t *testing.T) {
	t.Parallel()

	// request with no language cookie
	req, _ := http.NewRequest("GET", "/ping", nil)

	r := gin.Default()
	r.Use(middleware.I18n())
	r.GET("/ping", func(c *gin.Context) {
		lang := ginx.GetLang(c)
		assert.Equal(t, lang, i18n.LangDefault)
		c.String(http.StatusOK, "pong")
	})

	r.ServeHTTP(httptest.NewRecorder(), req)
}

func TestI18nMiddlewareWithCookies(t *testing.T) {
	t.Parallel()

	// request with language cookie
	req, _ := http.NewRequest("GET", "/ping", nil)
	req.AddCookie(&http.Cookie{Name: common.UserLanguageKey, Value: string(i18n.LangEN)})

	r := gin.Default()
	r.Use(middleware.RequestID())
	r.GET("/ping2", func(c *gin.Context) {
		lang := ginx.GetLang(c)
		assert.Equal(t, lang, i18n.LangEN)
		c.String(http.StatusOK, "pong")
	})

	r.ServeHTTP(httptest.NewRecorder(), req)
}
