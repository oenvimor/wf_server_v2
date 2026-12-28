package repo

import (
	"context"

	"wf_server_v2/internal/dao"
	"wf_server_v2/internal/domain"
)

type Task struct {
	mysql *dao.MySQL
}

func NewTask(mysql *dao.MySQL) *Task {
	return &Task{mysql: mysql}
}

func (r *Task) Create(ctx context.Context, task domain.Task) (domain.Task, bool, error) {
	if task.RequirementID != nil {
		return r.mysql.InsertTaskFromRequirement(ctx, task)
	}
	if err := r.mysql.InsertTask(ctx, task); err != nil {
		return domain.Task{}, false, err
	}
	return task, true, nil
}
