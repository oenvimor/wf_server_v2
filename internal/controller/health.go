package controller

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"wf_server_v2/internal/service"
)

type Health struct {
	service *service.Health
}

func NewHealth(service *service.Health) *Health {
	return &Health{service: service}
}

func (h *Health) Check(c *gin.Context) {
	if err := h.service.Check(c.Request.Context()); err != nil {
		log.Printf("数据库健康检查失败：%v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
