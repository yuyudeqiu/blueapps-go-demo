// Package serializer ...
package serializer

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"bk.tencent.com/golang-demo/pkg/config"
	"bk.tencent.com/golang-demo/pkg/i18n"
)

// CacheRequest Cache API 请求结构
type CacheRequest struct {
	Message string `form:"message" binding:"required"`
	Backend string `form:"backend" binding:"required"`
	TTL     int    `form:"ttl" binding:"required"`
}

// CacheResponse Cache API 返回结构
type CacheResponse struct {
	Digest   string  `json:"digest"`
	HitCache bool    `json:"hitCache"`
	TimeCost float64 `json:"timeCost"`
}

// Validate ...
func (r *CacheRequest) Validate(c *gin.Context) error {
	ctx := c.Request.Context()
	if !slices.Contains([]string{"memory", "redis"}, r.Backend) {
		return errors.New(i18n.T(ctx, "unsupported cache backend"))
	}
	if r.Backend == "redis" && config.G.Platform.Addons.Redis == nil {
		return errors.New(i18n.T(ctx, "redis cache backend is not enabled"))
	}
	return nil
}
