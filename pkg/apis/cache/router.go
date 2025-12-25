// Package cache 实现缓存实例 (redis/内存缓存)
package cache

import (
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/cache/handler"
)

// Register ...
func Register(rg *gin.RouterGroup) {
	cacheRouter := rg.Group("/cache")
	cacheRouter.GET("", handler.CacheQuery)
}
