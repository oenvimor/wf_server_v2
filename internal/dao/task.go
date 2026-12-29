package dao

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"wf_server_v2/internal/domain"
)

func (m *MySQL) CreateTask(ctx context.Context, task domain.Task) error {
	record := taskRecord(task)
	return m.db.WithContext(ctx).Create(&record).Error
}

func (m *MySQL) CreateTaskFromRequirement(ctx context.Context, id string, build func(title string) (domain.Task, error)) (domain.Task, bool, error) {
	var task domain.Task
	created := false
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var requirement requirementRecord
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("title").
			Where("id = ?", id).
			Take(&requirement).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrRequirementNotFound
		}
		if err != nil {
			return err
		}

		var existing taskRecord
		err = tx.Where("requirement_id = ?", id).Take(&existing).Error
		if err == nil {
			task = domain.Task(existing)
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// Hold the requirement lock through session creation to avoid duplicate threads.
		task, err = build(requirement.Title)
		if err != nil {
			return err
		}
		record := taskRecord(task)
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		created = true
		return nil
	})
	return task, created, err
}

func (m *MySQL) UpdateTaskExecution(ctx context.Context, task domain.Task) error {
	result := m.db.WithContext(ctx).Model(&taskRecord{}).
		Where("id = ? AND status = ?", task.ID, "pending").
		Select("TurnID", "Status", "UpdatedAt").
		Updates(taskRecord{TurnID: task.TurnID, Status: task.Status})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("任务不存在或不再处于 pending 状态")
	}
	return nil
}

// 仅更新同一轮仍在运行的任务，重复通知不覆盖最终状态。
func (m *MySQL) UpdateTaskCompletion(ctx context.Context, task domain.Task) error {
	return m.db.WithContext(ctx).Model(&taskRecord{}).
		Where("id = ? AND thread_id = ? AND turn_id = ? AND status = ?", task.ID, task.ThreadID, task.TurnID, "running").
		Select("Status", "ReplyText", "UpdatedAt").
		Updates(taskRecord{Status: task.Status, ReplyText: task.ReplyText}).Error
}
