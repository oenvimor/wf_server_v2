package bootstrap

import (
	"net/http"
	"time"

	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/repo"
	"wf_server_v2/internal/router"
	"wf_server_v2/internal/service"
)

type App struct {
	Server   *http.Server
	external externalDependencies
}

func New() (*App, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}

	external, err := initExternalDependencies(cfg)
	if err != nil {
		return nil, err
	}

	healthRepo := repo.NewHealth(external.mysql)
	healthService := service.NewHealth(healthRepo)
	healthController := controller.NewHealth(healthService)

	taskRepo := repo.NewTask(external.mysql)
	taskService := service.NewTask(taskRepo, external.ollamaService, external.codexService)
	taskController := controller.NewTask(taskService)

	return &App{
		Server: &http.Server{
			Addr:              cfg.httpAddr,
			Handler:           router.New(healthController, taskController),
			ReadHeaderTimeout: 5 * time.Second,
		},
		external: external,
	}, nil
}

func (a *App) Close() error {
	return a.external.close()
}
