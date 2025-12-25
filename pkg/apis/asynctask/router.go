// Package asynctask ...
package asynctask

import (
	"github.com/gin-gonic/gin"

	"bk.tencent.com/golang-demo/pkg/apis/asynctask/handler"
)

// Register ...
func Register(rg *gin.RouterGroup) {
	// task
	taskRouter := rg.Group("/tasks")
	taskRouter.GET("", handler.ListTasks)
	taskRouter.POST("", handler.CreateTask)

	// periodic task
	periodicTaskRouter := rg.Group("/periodic-tasks")
	periodicTaskRouter.GET("", handler.ListPeriodicTasks)
	periodicTaskRouter.POST("", handler.CreatePeriodicTask)
	periodicTaskRouter.DELETE("/:id", handler.DeletePeriodicTask)
	periodicTaskRouter.PUT("/:id/enabled", handler.TogglePeriodicTaskEnabled)
}
