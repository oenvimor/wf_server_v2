package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	codex "wf_codex"
	"wf_server_v2/internal/response"
)

type ListCodexModelsRequest struct {
	Cursor string `form:"cursor"`
}

func (h *Task) ListModels(c *gin.Context) {
	var req ListCodexModelsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_query", "模型列表查询参数无效")
		return
	}
	result, err := h.service.ListModels(c.Request.Context(), req.Cursor)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "codex_model_list_failed", "暂时无法读取 Codex 模型列表")
		return
	}
	if result.Data == nil {
		result.Data = []codex.Model{}
	}
	response.Success(c, http.StatusOK, response.CodexModelsResponse{Models: result.Data, NextCursor: result.NextCursor})
}
