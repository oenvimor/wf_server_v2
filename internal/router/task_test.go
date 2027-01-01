package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	codexclient "wf_codex"
	"wf_common/trace"

	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/domain"
	"wf_server_v2/internal/service"
)

func TestCreateTaskValidation(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "projects", "workspace")
	if err := os.MkdirAll(workspace, 0755); err != nil {
		t.Fatal(err)
	}
	runGit(t, workspace, "init", "-q")
	runGit(t, workspace, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", "初始化")
	worktree := filepath.Join(t.TempDir(), "linked")
	runGit(t, workspace, "worktree", "add", "--detach", "-q", worktree)
	outside := t.TempDir()
	nested := filepath.Join(workspace, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}
	symlinkOnly := t.TempDir()
	if err := os.Symlink(workspace, filepath.Join(symlinkOnly, "link")); err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	if err := os.Mkdir(filepath.Join(fake, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	bare := t.TempDir()
	runGit(t, bare, "init", "--bare", "-q")
	file := filepath.Join(root, "file.txt")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}

	store := &taskStoreStub{}
	var modelTraceID string
	model := ollamaServiceStub{onGenerate: func(ctx context.Context) {
		modelTraceID = trace.ID(ctx)
	}}
	codex := &codexServiceStub{store: store}
	engine := New(nil, controller.NewTask(service.NewTask(store, model, codex)))
	body := func(path, requirement, requirementID string) string {
		t.Helper()
		b, err := json.Marshal(controller.CreateTaskRequest{
			RepositoryPath: path,
			Requirement:    requirement,
			RequirementID:  requirementID,
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	valid := body(workspace, "  支持任务创建  ", "")
	t.Run("session failure and retry", func(t *testing.T) {
		data := body(workspace, "测试重试", "21c6d2ea-8557-420d-b7d6-5b7842df09cd")
		post := func(want int) {
			t.Helper()
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(data))
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, req)
			if res.Code != want {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
		}
		codex.err = context.DeadlineExceeded
		post(http.StatusBadGateway)
		if store.saved.ID != "" {
			t.Fatal("会话失败时写入了任务")
		}
		codex.err = nil
		post(http.StatusCreated)
		if store.saved.ThreadID != "thread-test" {
			t.Fatal("没有保存会话 ID")
		}
		codex.turnTraceID = ""
		codex.traceID = ""
		post(http.StatusOK)
		if codex.traceID != "" || codex.turnTraceID != "" {
			t.Fatal("重复请求创建了新会话")
		}
	})
	t.Run("turn failure and state persistence", func(t *testing.T) {
		data := strings.TrimSuffix(valid, "}") + `,"implementationApproach":"  分步验证  "}`
		post := func(want int, code string) {
			t.Helper()
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(data)))
			if res.Code != want || !strings.Contains(res.Body.String(), code) {
				t.Fatal(res.Code, res.Body)
			}
		}
		codex.turnErr = context.DeadlineExceeded
		post(502, "codex_turn_start_failed")
		if store.saved.Status != "failed" || store.saved.TurnID != "" || codex.message != "支持任务创建\n\n实现思路：\n分步验证" {
			t.Fatal(store.saved, codex.message)
		}
		codex.turnErr = nil
		store.updateErr = context.DeadlineExceeded
		post(503, "task_turn_update_failed")
		store.updateErr = nil
	})
	t.Run("completion waits for execution update", func(t *testing.T) {
		events := make(chan codexclient.TurnCompleted, 1)
		var event codexclient.TurnCompleted
		if err := json.Unmarshal([]byte(`{"threadId":"thread-test","turn":{"id":"turn-test","status":"completed"}}`), &event); err != nil {
			t.Fatal(err)
		}
		events <- event
		close(events)
		updates := make(chan string, 1)
		localStore := &taskStoreStub{onCompletion: func(ctx context.Context, task domain.Task) {
			if task.Status != "completed" || task.TurnID != "turn-test" {
				t.Errorf("unexpected update: %+v", task)
			}
			updates <- trace.ID(ctx)
		}}
		localCodex := &codexServiceStub{store: localStore, completion: events}
		localEngine := New(nil, controller.NewTask(service.NewTask(localStore, model, localCodex)))
		res := httptest.NewRecorder()
		localEngine.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(valid)))
		if res.Code != http.StatusCreated || localStore.saved.Status != "running" {
			t.Fatal(res.Code, res.Body, localStore.saved)
		}
		select {
		case id := <-updates:
			if id == "" || id != res.Header().Get(trace.Header) {
				t.Fatal("completion trace mismatch", id)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("completion was not processed")
		}
	})
	tests := []struct {
		name, contentType, body, code string
		status                        int
	}{
		{"valid manual task", "application/json", valid, "200", 201},
		{"valid requirement task", "application/json; charset=utf-8", body(root, "需求正文", "51c6d2ea-8557-420d-b7d6-5b7842df09cd"), "200", 201},
		{"missing requirement", "application/json", body(root, "需求正文", "11111111-1111-1111-1111-111111111111"), "requirement_not_found", 404},
		{"empty requirement", "application/json", body(workspace, "  ", ""), "validation_error", 400},
		{"invalid requirement id", "application/json", body(workspace, "需求正文", "bad-id"), "validation_error", 400},
		{"relative workspace", "application/json", body("workspace", "需求正文", ""), "validation_error", 400},
		{"missing workspace", "application/json", body(filepath.Join(root, "missing"), "需求正文", ""), "validation_error", 400},
		{"workspace is a file", "application/json", body(file, "需求正文", ""), "validation_error", 400},
		{"no repository", "application/json", body(outside, "需求正文", ""), "validation_error", 400},
		{"fake git directory", "application/json", body(fake, "需求正文", ""), "validation_error", 400},
		{"linked worktree", "application/json", body(worktree, "需求正文", ""), "200", 201},
		{"bare repository", "application/json", body(bare, "需求正文", ""), "validation_error", 400},
		{"parent repository only", "application/json", body(nested, "需求正文", ""), "validation_error", 400},
		{"child symlink only", "application/json", body(symlinkOnly, "需求正文", ""), "validation_error", 400},
		{"unsupported title field", "application/json", strings.TrimSuffix(valid, "}") + `,"title":"手填标题"}`, "invalid_json", 400},
		{"malformed json", "application/json", "{", "invalid_json", 400},
		{"null body", "application/json", "null", "validation_error", 400},
		{"body larger than 1 MiB", "application/json", body(workspace, strings.Repeat("a", 1<<20), ""), "200", 201},
		{"no content type", "", valid, "200", 201},
		{"different content type", "text/plain", valid, "200", 201},
		{"invalid body without content type", "", "{", "invalid_json", 400},
	}
	traceIDs := make(map[string]bool)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(tt.body))
			if tt.contentType != "" {
				request.Header.Set("Content-Type", tt.contentType)
			}
			response := httptest.NewRecorder()
			codex.turnTraceID = ""
			codex.traceID = ""
			modelTraceID = ""
			engine.ServeHTTP(response, request)
			traceID := response.Header().Get(trace.Header)
			if traceID == "" || traceIDs[traceID] {
				t.Fatalf("请求缺少新的 trace ID：%q", traceID)
			}
			traceIDs[traceID] = true
			if tt.name == "valid manual task" && modelTraceID != traceID {
				t.Fatalf("标题服务的 trace ID 为 %q，期望 %q", modelTraceID, traceID)
			}
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.status, response.Body)
			}
			var result struct {
				Code   string          `json:"code"`
				Data   json.RawMessage `json:"data"`
				Msg    string          `json:"msg"`
				Detail *string         `json:"detail"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Code != tt.code {
				t.Fatalf("code = %q, want %q", result.Code, tt.code)
			}
			if result.Detail == nil || *result.Detail != "" {
				t.Fatalf("响应 detail 格式不正确：%s", response.Body)
			}
			if tt.status != http.StatusCreated && (codex.traceID != "" || codex.turnTraceID != "") {
				t.Fatal("unexpected thread/start")
			}
			if tt.status == http.StatusCreated {
				if codex.message != store.saved.Requirement {
					t.Fatal("需求正文不一致")
				}
				if codex.traceID != traceID || codex.turnTraceID != traceID || store.updateTraceID != traceID {
					t.Fatal("missing session trace")
				}
				var task struct {
					TurnID   string `json:"turnId"`
					ThreadID string `json:"threadId"`
					ID       string `json:"id"`
					Title    string `json:"title"`
					Status   string `json:"status"`
				}
				wantTitle := "任务创建"
				if tt.name == "valid requirement task" {
					wantTitle = "沿用需求标题"
				}
				if err := json.Unmarshal(result.Data, &task); err != nil || task.ThreadID != "thread-test" || task.ID == "" || task.Title != wantTitle || task.Status != "running" || task.TurnID != "turn-test" || result.Msg != "" {
					t.Fatalf("创建成功响应格式不正确：%s", response.Body)
				}
			} else if string(result.Data) != "{}" || result.Msg == "" {
				t.Fatalf("错误响应格式不正确：%s", response.Body)
			}
		})
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

type taskStoreStub struct {
	onCompletion  func(context.Context, domain.Task)
	saved         domain.Task
	updateTraceID string
	updateErr     error
}

func (s *taskStoreStub) UpdateTaskExecution(ctx context.Context, task domain.Task) error {
	s.updateTraceID = trace.ID(ctx)
	if s.updateErr != nil {
		return s.updateErr
	}
	s.saved = task
	return nil
}

func (s *taskStoreStub) Create(_ context.Context, task domain.Task) error { s.saved = task; return nil }
func (s *taskStoreStub) CreateFromRequirement(ctx context.Context, id string, build func(string) (domain.Task, error)) (domain.Task, bool, error) {
	if id == "11111111-1111-1111-1111-111111111111" {
		return domain.Task{}, false, domain.ErrRequirementNotFound
	}
	if s.saved.RequirementID != nil && *s.saved.RequirementID == id {
		return s.saved, false, nil
	}
	task, err := build("沿用需求标题")
	if err != nil {
		return domain.Task{}, false, err
	}
	return task, true, s.Create(ctx, task)
}

func (c *codexServiceStub) StartTrackedTurn(ctx context.Context, threadID, text string) (string, <-chan codexclient.TurnCompleted, error) {
	c.turnTraceID = trace.ID(ctx)
	c.message = text
	if c.store.saved.Status != "pending" || threadID != c.store.saved.ThreadID {
		return "", nil, domain.ErrTurnStart
	}
	if c.turnErr != nil {
		return "", nil, c.turnErr
	}
	return "turn-test", c.completion, nil
}

func (c *codexServiceStub) SubscribeTurn(threadID, turnID string) (<-chan codexclient.TurnDelta, bool) {
	return nil, false
}

type codexServiceStub struct {
	completion           <-chan codexclient.TurnCompleted
	store                *taskStoreStub
	turnTraceID, message string
	turnErr              error
	traceID              string
	err                  error
}

func (c *codexServiceStub) StartThread(ctx context.Context, cwd string) (string, error) {
	c.traceID = trace.ID(ctx)
	if cwd == "" {
		return "", domain.ErrThreadStart
	}
	return "thread-test", c.err
}

type ollamaServiceStub struct {
	onGenerate func(context.Context)
}

func (s ollamaServiceStub) GenerateTaskTitle(ctx context.Context, _ string) (string, error) {
	s.onGenerate(ctx)
	return "任务创建", nil
}

func (s *taskStoreStub) UpdateTaskCompletion(ctx context.Context, task domain.Task) error {
	if s.onCompletion != nil {
		s.onCompletion(ctx, task)
	}
	return nil
}

func (c *codexServiceStub) ReadThread(context.Context, string) (codexclient.ThreadReadResponse, error) {
	return codexclient.ThreadReadResponse{Thread: json.RawMessage(`{"turns":[{"id":"old","status":"completed","items":[{"type":"agentMessage","text":"旧回复"}]},{"id":"turn-test","status":"completed","items":[{"type":"agentMessage","text":"完整回复"},{"type":"userMessage","text":"不要输出"}]}]}`)}, nil
}

func TestStreamReply(t *testing.T) {
	engine := New(nil, controller.NewTask(service.NewTask(nil, nil, &codexServiceStub{})))
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/threads/reply?threadId=thread-test&turnId=turn-test", nil))
	stream := res.Body.String()
	if res.Code != 200 || !strings.HasPrefix(res.Header().Get("Content-Type"), "text/event-stream") || !strings.Contains(stream, "event:reply") || !strings.Contains(stream, "完整回复") || strings.Contains(stream, "旧回复") || strings.Contains(stream, "不要输出") {
		t.Fatalf("unexpected SSE response: %d %s", res.Code, stream)
	}
}

func (c *codexServiceStub) ListModels(context.Context, codexclient.ModelListRequest) (codexclient.ModelListResponse, error) {
	return codexclient.ModelListResponse{}, nil
}
