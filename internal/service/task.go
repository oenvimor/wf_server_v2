package service

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	codex "wf_codex"
	"wf_common/trace"

	"wf_server_v2/internal/domain"
)

type CreateTaskParams struct {
	RepositoryPath         string
	Requirement            string
	ImplementationApproach string
	RequirementID          string
	Model                  string
	Effort                 string
}

type TaskStore interface {
	UpdateTaskCompletion(ctx context.Context, task domain.Task) error
	UpdateTaskExecution(ctx context.Context, task domain.Task) error
	Create(context.Context, domain.Task) error
	CreateFromRequirement(ctx context.Context, id string, build func(title string) (domain.Task, error)) (domain.Task, bool, error)
}

type OllamaService interface {
	GenerateTaskTitle(context.Context, string) (string, error)
}

type CodexService interface {
	ListModels(context.Context, codex.ModelListRequest) (codex.ModelListResponse, error)
	ReadThread(ctx context.Context, threadID string) (codex.ThreadReadResponse, error)
	StartTrackedTurn(ctx context.Context, threadID, text string) (string, <-chan codex.TurnCompleted, error)
	SubscribeTurn(threadID, turnID string) (<-chan codex.TurnDelta, bool)
	StartThread(ctx context.Context, cwd string) (string, error)
}
type codexTurnOptionsService interface {
	StartTrackedTurnWithOptions(context.Context, string, string, codex.TurnOptions) (string, <-chan codex.TurnCompleted, error)
}

type Task struct {
	codexService  CodexService
	repo          TaskStore
	ollamaService OllamaService
}

func NewTask(repo TaskStore, ollamaService OllamaService, codexService CodexService) *Task {
	return &Task{codexService: codexService, repo: repo, ollamaService: ollamaService}
}

type TaskValidationError struct {
	Message string
}

func (e *TaskValidationError) Error() string {
	return e.Message
}

func (s *Task) CreateTask(ctx context.Context, params CreateTaskParams) (domain.Task, bool, error) {
	params, err := s.ValidateCreate(ctx, params)
	if err != nil {
		return domain.Task{}, false, &TaskValidationError{Message: err.Error()}
	}

	task, created, err := s.createPending(ctx, params)
	if err != nil || !created {
		return task, created, err
	}
	return s.sendRequirement(ctx, task)
}

func (s *Task) createPending(ctx context.Context, params CreateTaskParams) (domain.Task, bool, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	task := domain.Task{
		ID:                     uuid.NewString(),
		RepositoryPath:         params.RepositoryPath,
		Requirement:            params.Requirement,
		ImplementationApproach: params.ImplementationApproach,
		Model:                  params.Model,
		Effort:                 params.Effort,
		Status:                 "pending",
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if params.RequirementID != "" {
		task.RequirementID = &params.RequirementID
		return s.repo.CreateFromRequirement(ctx, params.RequirementID, func(title string) (domain.Task, error) {
			task.Title = title
			return s.startSession(ctx, task)
		})
	}
	task.Title = s.manualTitle(ctx, params.Requirement)
	task, err := s.startSession(ctx, task)
	if err != nil {
		return domain.Task{}, false, err
	}
	if err = s.repo.Create(ctx, task); err != nil {
		return domain.Task{}, false, err
	}
	return task, true, nil
}

// 需求行锁和事务已释放，只有实际创建任务的请求会发送首条消息。
func (s *Task) sendRequirement(ctx context.Context, task domain.Task) (domain.Task, bool, error) {
	message := task.Requirement
	if task.ImplementationApproach != "" {
		message += "\n\n实现思路：\n" + task.ImplementationApproach
	}
	// 已落库的任务即使 HTTP 客户端断开也要完成发送和状态回写。
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	var id string
	var completion <-chan codex.TurnCompleted
	var sendErr error
	if svc, ok := s.codexService.(codexTurnOptionsService); ok {
		id, completion, sendErr = svc.StartTrackedTurnWithOptions(sendCtx, task.ThreadID, message, codex.TurnOptions{Model: task.Model, Effort: task.Effort})
	} else {
		id, completion, sendErr = s.codexService.StartTrackedTurn(sendCtx, task.ThreadID, message)
	}
	task.TurnID = id
	if sendErr == nil && id == "" {
		sendErr = errors.New("Codex 未返回 turnId")
	}
	task.Status = "running"
	if sendErr != nil {
		task.Status = "failed"
	}
	saveCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if err := s.repo.UpdateTaskExecution(saveCtx, task); err != nil {
		log.Printf("trace_id=%s task_id=%s turn_id=%s 保存发送状态失败：%v，发送错误：%v", trace.ID(ctx), task.ID, id, err, sendErr)
		return task, true, err
	}
	if completion != nil && sendErr == nil {
		go s.awaitCompletion(context.WithoutCancel(ctx), task, completion)
	}
	if sendErr != nil {
		return task, true, fmt.Errorf("%w: %w", domain.ErrTurnStart, sendErr)
	}
	return task, true, nil
}

func (s *Task) startSession(ctx context.Context, task domain.Task) (domain.Task, error) {
	id, err := s.codexService.StartThread(ctx, task.RepositoryPath)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: %w", domain.ErrThreadStart, err)
	}
	if id == "" {
		return domain.Task{}, domain.ErrThreadStart
	}
	task.ThreadID = id
	return task, nil
}

func (s *Task) manualTitle(ctx context.Context, requirement string) string {
	title, err := s.ollamaService.GenerateTaskTitle(ctx, requirement)
	if err == nil {
		return title
	}
	log.Printf("trace_id=%s Ollama 生成任务标题失败，使用需求正文：%v", trace.ID(ctx), err)

	for line := range strings.SplitSeq(requirement, "\n") {
		if title := shortTitle(line); title != "" {
			return title
		}
	}
	return "新开发任务"
}

func shortTitle(text string) string {
	text = strings.TrimFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r)
	})
	runes := []rune(text)
	if len(runes) > 10 {
		return strings.TrimSpace(string(runes[:10]))
	}
	return text
}

func (s *Task) ValidateCreate(ctx context.Context, params CreateTaskParams) (CreateTaskParams, error) {
	params.RepositoryPath = strings.TrimSpace(params.RepositoryPath)
	params.Requirement = strings.TrimSpace(params.Requirement)
	params.ImplementationApproach = strings.TrimSpace(params.ImplementationApproach)
	params.Model = strings.TrimSpace(params.Model)
	params.Effort = strings.TrimSpace(params.Effort)
	params.RequirementID = strings.TrimSpace(params.RequirementID)

	if !filepath.IsAbs(params.RepositoryPath) {
		return CreateTaskParams{}, errors.New("repositoryPath 必须是绝对路径")
	}
	if params.Requirement == "" {
		return CreateTaskParams{}, errors.New("requirement 不能为空")
	}
	if params.RequirementID != "" && (len(params.RequirementID) != 36 || uuid.Validate(params.RequirementID) != nil) {
		return CreateTaskParams{}, errors.New("requirementId 必须是有效的 UUID")
	}

	path, err := resolveDirectory(params.RepositoryPath)
	if err != nil {
		return CreateTaskParams{}, errors.New("repositoryPath 不存在、不可访问或不是目录")
	}
	if err := checkGitWorkspace(ctx, path); err != nil {
		return CreateTaskParams{}, err
	}
	params.RepositoryPath = path
	return params, nil
}

func resolveDirectory(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("路径不是目录")
	}
	return resolved, nil
}

func checkGitWorkspace(ctx context.Context, workspace string) error {
	git, err := exec.LookPath("git")
	if err != nil {
		return errors.New("找不到 Git，无法校验仓库")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	found := false
	err = filepath.WalkDir(workspace, func(path string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if path == workspace {
				return walkErr
			}
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		if path != workspace && entry.Name() == ".git" {
			return filepath.SkipDir
		}

		// 普通仓库使用 .git 目录，linked worktree 和子模块可以使用 .git 文件。
		if _, err := os.Lstat(filepath.Join(path, ".git")); err != nil {
			return nil
		}
		output, err := exec.CommandContext(ctx, git, "-C", path, "rev-parse", "--show-toplevel").Output()
		if err == nil && filepath.Clean(strings.TrimSuffix(string(output), "\n")) == path {
			found = true
			return filepath.SkipAll
		}
		return ctx.Err()
	})
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("Git 仓库扫描超时，请选择更具体的目录")
	}
	if err != nil {
		return errors.New("无法扫描所选目录")
	}
	if !found {
		return errors.New("所选目录下未找到有效的 Git 仓库")
	}
	return nil
}
