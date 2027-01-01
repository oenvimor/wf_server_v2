package service

import (
	"context"

	codex "wf_codex"
)

func (s *Task) ListModels(ctx context.Context, cursor string) (codex.ModelListResponse, error) {
	return s.codexService.ListModels(ctx, codex.ModelListRequest{Cursor: cursor})
}
