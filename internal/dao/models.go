package dao

import (
	"context"
	"time"
)

type requirementRecord struct {
	ID    string `gorm:"type:char(36);primaryKey;not null"`
	Title string `gorm:"type:varchar(255);not null"`
}

func (requirementRecord) TableName() string { return "workflow_requirements" }

type taskRecord struct {
	TurnID                 string    `gorm:"type:varchar(128)"`
	ThreadID               string    `gorm:"type:varchar(128)"`
	ID                     string    `gorm:"type:char(36);primaryKey;not null"`
	Title                  string    `gorm:"type:varchar(255);not null"`
	RepositoryPath         string    `gorm:"type:text;not null"`
	Requirement            string    `gorm:"type:longtext;not null"`
	ImplementationApproach string    `gorm:"type:longtext;not null"`
	RequirementID          *string   `gorm:"type:char(36);uniqueIndex:uq_workflow_tasks_requirement_id"`
	Model                  string    `gorm:"type:varchar(128)"`
	Effort                 string    `gorm:"type:varchar(32)"`
	Status                 string    `gorm:"type:varchar(32);not null"`
	CreatedAt              time.Time `gorm:"type:datetime(6);not null"`
	UpdatedAt              time.Time `gorm:"type:datetime(6);not null"`
}

func (taskRecord) TableName() string { return "workflow_tasks" }

func (m *MySQL) Migrate(ctx context.Context) error {
	return m.db.WithContext(ctx).Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4").AutoMigrate(&requirementRecord{}, &taskRecord{})
}
