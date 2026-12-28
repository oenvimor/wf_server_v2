package dao

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"wf_server_v2/internal/domain"
)

func (m *MySQL) InsertTask(ctx context.Context, task domain.Task) error {
	record := taskRecord(task)
	return m.db.WithContext(ctx).Create(&record).Error
}

func (m *MySQL) InsertTaskFromRequirement(ctx context.Context, task domain.Task) (domain.Task, bool, error) {
	created := false
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var requirement requirementRecord
		err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("title").
			Where("id = ?", *task.RequirementID).
			Take(&requirement).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrRequirementNotFound
		}
		if err != nil {
			return err
		}

		var existing taskRecord
		err = tx.Where("requirement_id = ?", *task.RequirementID).Take(&existing).Error
		if err == nil {
			task = domain.Task(existing)
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		task.Title = requirement.Title
		record := taskRecord(task)
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		created = true
		return nil
	})
	return task, created, err
}
