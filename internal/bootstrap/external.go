package bootstrap

import (
	ollama "wf_ollama"

	"wf_server_v2/internal/dao"
)

type externalDependencies struct {
	mysql         *dao.MySQL
	ollamaService *ollama.Service
}

func initExternalDependencies(cfg config) (externalDependencies, error) {
	mysql, err := dao.OpenMySQL(cfg.mysqlDSN)
	if err != nil {
		return externalDependencies{}, err
	}
	return externalDependencies{
		mysql:         mysql,
		ollamaService: ollama.New(),
	}, nil
}

func (d externalDependencies) close() error {
	return d.mysql.Close()
}
