package router

import (
	"github.com/gin-gonic/gin"

	"wf_server_v2/internal/controller"
)

func New(health *controller.Health) *gin.Engine {
	engine := gin.Default()
	api := engine.Group("/api")
	api.GET("/health", health.Check)
	return engine
}
