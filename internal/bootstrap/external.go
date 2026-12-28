package bootstrap

import (
	"errors"

	codex "wf_codex"
	ollama "wf_ollama"

	"wf_server_v2/internal/dao"
)

type externalDependencies struct {
	codexService  *codex.Service
	mysql         *dao.MySQL
	ollamaService *ollama.Service
}

func initExternalDependencies(cfg config) (externalDependencies, error) {
	mysql, err := dao.OpenMySQL(cfg.mysqlDSN)
	if err != nil {
		return externalDependencies{}, err
	}
	codexService, err := codex.New()
	if err != nil {
		return externalDependencies{}, errors.Join(err, mysql.Close())
	}
	return externalDependencies{
		codexService:  codexService,
		mysql:         mysql,
		ollamaService: ollama.New(),
	}, nil
}

func (d externalDependencies) close() error {
	d.codexService.Close()
	return d.mysql.Close()
}
