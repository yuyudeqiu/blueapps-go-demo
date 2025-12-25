// Package cloudapi ...
package cloudapi

import (
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/cloudapi/handler"
)

// Register ...
func Register(rg *gin.RouterGroup) {
	// email
	emailRouter := rg.Group("/emails")
	emailRouter.POST("", handler.SendEmail)
}
