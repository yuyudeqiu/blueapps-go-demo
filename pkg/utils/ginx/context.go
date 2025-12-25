// Package ginx 提供一些 Gin 框架相关的工具
package ginx

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"

	"bk.tencent.com/golang-demo/pkg/common"
	"bk.tencent.com/golang-demo/pkg/i18n"
)

// GetRequestID ...
func GetRequestID(c *gin.Context) string {
	return c.GetString(common.RequestIDCtxKey)
}

// SetRequestID ...
func SetRequestID(c *gin.Context, requestID string) {
	c.Set(common.RequestIDCtxKey, requestID)
}

// GetError ...
func GetError(c *gin.Context) (err any, ok bool) {
	return c.Get(common.ErrorCtxKey)
}

// SetError ...
func SetError(c *gin.Context, err error) {
	c.Set(common.ErrorCtxKey, err)
}

// GetUserID ...
func GetUserID(c *gin.Context) string {
	return c.GetString(common.UserIDCtxKey)
}

// SetUserID ...
func SetUserID(c *gin.Context, userID string) {
	c.Set(common.UserIDCtxKey, userID)
}

// GetLang ...
func GetLang(c *gin.Context) i18n.Lang {
	lang, ok := c.Get(common.UserLanguageKey)
	if !ok {
		return i18n.LangDefault
	}
	return lang.(i18n.Lang)
}

// SetLang ...
func SetLang(c *gin.Context, lang i18n.Lang) {
	c.Set(common.UserLanguageKey, lang)
}

// GetTracer 获取 tracer（the creator of Spans）
func GetTracer(c *gin.Context) trace.Tracer {
	tracer, ok := c.Get(common.TracerCtxKey)
	if !ok {
		return nil
	}
	return tracer.(trace.Tracer)
}

// SetTracer ...
func SetTracer(c *gin.Context, tracer trace.Tracer) {
	c.Set(common.TracerCtxKey, tracer)
}
