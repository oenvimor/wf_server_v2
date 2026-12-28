package service

import (
	"context"
	"time"

	"wf_server_v2/internal/repo"
)

type Health struct {
	repo *repo.Health
}

func NewHealth(repo *repo.Health) *Health {
	return &Health{repo: repo}
}

func (h *Health) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return h.repo.CheckDatabase(ctx)
}
