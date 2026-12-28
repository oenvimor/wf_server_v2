package bootstrap

import (
	"context"

	"wf_server_v2/internal/dao"
)

func Migrate(ctx context.Context) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	db, err := dao.OpenMySQL(cfg.mysqlDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.Migrate(ctx)
}
