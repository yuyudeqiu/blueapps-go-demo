// Package crud ...
package crud

import (
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/crud/handler"
)

// Register ...
func Register(rg *gin.RouterGroup) {
	// category
	categoryRouter := rg.Group("/categories")
	categoryRouter.GET("", handler.ListCategories)
	categoryRouter.POST("", handler.CreateCategory)
	categoryRouter.GET("/:id", handler.RetrieveCategory)
	categoryRouter.PUT("/:id", handler.UpdateCategory)
	categoryRouter.DELETE("/:id", handler.DestroyCategory)

	// entry
	entryRouter := rg.Group("/entries")
	entryRouter.GET("", handler.ListEntries)
	entryRouter.POST("", handler.CreateEntry)
	entryRouter.GET("/:id", handler.RetrieveEntry)
	entryRouter.PUT("/:id", handler.UpdateEntry)
	entryRouter.DELETE("/:id", handler.DestroyEntry)
}
