package domain

import (
	"errors"
	"time"
)

var ErrRequirementNotFound = errors.New("需求不存在")

var ErrTurnStart = errors.New("发送 Codex 消息失败")

var ErrThreadStart = errors.New("创建 Codex 会话失败")

type Task struct {
	TurnID                 string    `json:"turnId"`
	ThreadID               string    `json:"threadId"`
	ID                     string    `json:"id"`
	Title                  string    `json:"title"`
	RepositoryPath         string    `json:"repositoryPath"`
	Requirement            string    `json:"requirement"`
	ImplementationApproach string    `json:"implementationApproach"`
	RequirementID          *string   `json:"requirementId,omitempty"`
	Model                  string    `json:"model,omitempty"`
	Effort                 string    `json:"effort,omitempty"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}
