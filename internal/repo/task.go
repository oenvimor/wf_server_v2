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

func (r *Task) Create(ctx context.Context, task domain.Task) error {
	return r.mysql.CreateTask(ctx, task)
}

func (r *Task) CreateFromRequirement(ctx context.Context, id string, build func(title string) (domain.Task, error)) (domain.Task, bool, error) {
	return r.mysql.CreateTaskFromRequirement(ctx, id, build)
}

func (r *Task) UpdateTaskExecution(ctx context.Context, task domain.Task) error {
	return r.mysql.UpdateTaskExecution(ctx, task)
}

func (r *Task) UpdateTaskCompletion(ctx context.Context, task domain.Task) error {
	return r.mysql.UpdateTaskCompletion(ctx, task)
}
