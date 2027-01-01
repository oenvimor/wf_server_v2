package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	codex "wf_codex"
	"wf_common/trace"
	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/service"
)

type modelListStub struct {
	codexServiceStub
	traceID string
	cursor  string
}

func (s *modelListStub) ListModels(ctx context.Context, req codex.ModelListRequest) (codex.ModelListResponse, error) {
	s.traceID, s.cursor = trace.ID(ctx), req.Cursor
	return codex.ModelListResponse{Data: []codex.Model{{Model: "test-model", DefaultReasoningEffort: "high"}}}, nil
}

func TestListCodexModels(t *testing.T) {
	stub := &modelListStub{}
	engine := New(nil, controller.NewTask(service.NewTask(nil, nil, stub)))
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/codex/models?cursor=next", nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"model":"test-model"`) || !strings.Contains(res.Body.String(), `"defaultReasoningEffort":"high"`) {
		t.Fatalf("unexpected response %d: %s", res.Code, res.Body)
	}
	if id := res.Header().Get(trace.Header); id == "" || id != stub.traceID || stub.cursor != "next" {
		t.Fatalf("unexpected trace or cursor: header=%q downstream=%q cursor=%q", id, stub.traceID, stub.cursor)
	}
}
