// Package objstorage ...
package objstorage

import (
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/objstorage/handler"
)

// Register ...
func Register(rg *gin.RouterGroup) {
	// 对象存储
	storageRouter := rg.Group("/obj-storage")
	// 目录
	storageRouter.POST("dirs", handler.CreateDir)
	storageRouter.DELETE("dirs", handler.DeleteDir)
	// 对象
	storageRouter.GET("objects", handler.ListObjects)
	storageRouter.POST("objects", handler.UploadObject)
	storageRouter.GET("objects/download", handler.DownloadObject)
	storageRouter.DELETE("objects", handler.DeleteObject)
}
