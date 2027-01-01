package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/response"
)

func init() {
	gin.EnableJsonDecoderDisallowUnknownFields()
}

func New(health *controller.Health, task *controller.Task) *gin.Engine {
	engine := gin.New()
	engine.Use(traceRequest, gin.CustomRecovery(func(c *gin.Context, _ any) {
		c.Abort()
		if !c.Writer.Written() {
			response.Error(c, http.StatusInternalServerError, "internal_error", "服务内部错误")
		}
	}))
	engine.HandleMethodNotAllowed = true
	engine.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "not_found", "接口不存在")
	})
	engine.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "method_not_allowed", "不支持此请求方法")
	})

	api := engine.Group("/api")
	api.GET("/health", health.Check)
	api.POST("/tasks", task.Create)
	api.GET("/codex/models", task.ListModels)
	api.GET("/threads/reply", task.StreamReply)

	return engine
}
