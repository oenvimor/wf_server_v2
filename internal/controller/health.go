package controller

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"wf_common/trace"

	"wf_server_v2/internal/response"
	"wf_server_v2/internal/service"
)

type Health struct {
	service *service.Health
}

func NewHealth(service *service.Health) *Health {
	return &Health{service: service}
}

func (h *Health) Check(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.service.Check(ctx); err != nil {
		log.Printf("trace_id=%s 数据库健康检查失败：%v", trace.ID(ctx), err)
		response.Error(c, http.StatusServiceUnavailable, "database_unavailable", "数据库暂时不可用")
		return
	}
	response.Success(c, http.StatusOK, response.HealthResponse{Status: "ok"})
}
