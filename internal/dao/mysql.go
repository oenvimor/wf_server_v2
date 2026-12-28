package dao

import (
	"context"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MySQL struct {
	db *gorm.DB
}

func OpenMySQL(dsn string) (*MySQL, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败：%w", err)
	}
	return &MySQL{db: db}, nil
}

func (m *MySQL) Ping(ctx context.Context) error {
	pool, err := m.db.DB()
	if err != nil {
		return err
	}
	return pool.PingContext(ctx)
}

func (m *MySQL) Close() error {
	pool, err := m.db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}
