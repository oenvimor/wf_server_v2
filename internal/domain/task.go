package domain

import (
	"errors"
	"time"
)

var ErrRequirementNotFound = errors.New("需求不存在")

type Task struct {
	ID                     string    `json:"id"`
	Title                  string    `json:"title"`
	RepositoryPath         string    `json:"repositoryPath"`
	Requirement            string    `json:"requirement"`
	ImplementationApproach string    `json:"implementationApproach"`
	RequirementID          *string   `json:"requirementId,omitempty"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}
