package repo

import (
	"context"

	"wf_server_v2/internal/dao"
)

type Health struct {
	mysql *dao.MySQL
}

func NewHealth(mysql *dao.MySQL) *Health {
	return &Health{mysql: mysql}
}

func (h *Health) CheckDatabase(ctx context.Context) error {
	return h.mysql.Ping(ctx)
}
