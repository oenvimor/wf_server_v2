package service

import (
	"context"
	"log"
	"time"

	codex "wf_codex"
	"wf_common/trace"
	"wf_server_v2/internal/domain"
)

func (s *Task) awaitCompletion(ctx context.Context, task domain.Task, completion <-chan codex.TurnCompleted) {
	event, ok := <-completion
	if !ok {
		log.Printf("trace_id=%s task_id=%s turn_id=%s App Server 已退出，未收到执行结果", trace.ID(ctx), task.ID, task.TurnID)
		return
	}
	task.Status = event.Turn.Status
	task.ReplyText = event.ReplyText
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	err := s.repo.UpdateTaskCompletion(ctx, task)
	log.Printf("trace_id=%s task_id=%s turn_id=%s status=%s duration=%s error=%v", trace.ID(ctx), task.ID, task.TurnID, task.Status, time.Since(start), err)
}
