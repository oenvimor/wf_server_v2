package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"wf_common/trace"

	"wf_server_v2/internal/domain"
	"wf_server_v2/internal/response"
	"wf_server_v2/internal/service"
)

type CreateTaskRequest struct {
	RepositoryPath         string `json:"repositoryPath"`
	Requirement            string `json:"requirement"`
	ImplementationApproach string `json:"implementationApproach"`
	RequirementID          string `json:"requirementId"`
	Model                  string `json:"model"`
	Effort                 string `json:"effort"`
}

type Task struct {
	service *service.Task
}

func NewTask(taskService *service.Task) *Task {
	return &Task{service: taskService}
}

func (h *Task) Create(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_json", "请求体须为一个仅包含受支持字段的 JSON 对象")
		return
	}

	ctx := c.Request.Context()
	task, created, err := h.service.CreateTask(ctx, service.CreateTaskParams(req))
	if err != nil {
		var invalid *service.TaskValidationError
		switch {
		case errors.As(err, &invalid):
			response.Error(c, http.StatusBadRequest, "validation_error", invalid.Error())
		case errors.Is(err, domain.ErrTurnStart):
			log.Printf("trace_id=%s task_id=%s 发送需求失败：%v", trace.ID(ctx), task.ID, err)
			response.Error(c, http.StatusBadGateway, "codex_turn_start_failed", "任务已保存，未能确认 Codex 开始执行")
		case errors.Is(err, domain.ErrThreadStart):
			log.Printf("trace_id=%s 创建任务失败：%v", trace.ID(ctx), err)
			response.Error(c, http.StatusBadGateway, "codex_thread_start_failed", "无法创建 Codex 会话")
		case created:
			response.Error(c, http.StatusServiceUnavailable, "task_turn_update_failed", "任务已保存，发送状态回写失败，请勿重复提交")
		case errors.Is(err, domain.ErrRequirementNotFound):
			response.Error(c, http.StatusNotFound, "requirement_not_found", "需求不存在")
		default:
			log.Printf("trace_id=%s 创建任务失败：%v", trace.ID(ctx), err)
			response.Error(c, http.StatusServiceUnavailable, "task_storage_unavailable", "暂时无法保存任务")
		}
		return
	}

	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	response.Success(c, status, response.CreateTaskResponse{TurnID: task.TurnID, ThreadID: task.ThreadID, ID: task.ID, Title: task.Title, Status: task.Status})
}
