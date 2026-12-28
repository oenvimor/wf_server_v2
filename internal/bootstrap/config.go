package bootstrap

import (
	"errors"
	"os"
)

type config struct {
	mysqlDSN string
	httpAddr string
}

func loadConfig() (config, error) {
	cfg := config{
		mysqlDSN: os.Getenv("WF_V2_MYSQL_DSN"),
		httpAddr: os.Getenv("WF_V2_HTTP_ADDR"),
	}
	if cfg.mysqlDSN == "" {
		return config{}, errors.New("请设置 WF_V2_MYSQL_DSN，连接新服务的数据库")
	}
	if cfg.httpAddr == "" {
		cfg.httpAddr = "127.0.0.1:8788"
	}
	return cfg, nil
}
