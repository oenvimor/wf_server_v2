package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/dao"
	"wf_server_v2/internal/repo"
	"wf_server_v2/internal/router"
	"wf_server_v2/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("WF_V2_MYSQL_DSN")
	if dsn == "" {
		return errors.New("请设置 WF_V2_MYSQL_DSN，连接新服务的数据库")
	}
	addr := os.Getenv("WF_V2_HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8788"
	}

	mysql, err := dao.OpenMySQL(dsn)
	if err != nil {
		return err
	}
	defer func() {
		if err := mysql.Close(); err != nil {
			log.Printf("关闭 MySQL 连接池失败：%v", err)
		}
	}()

	healthRepo := repo.NewHealth(mysql)
	healthService := service.NewHealth(healthRepo)
	healthController := controller.NewHealth(healthService)

	server := &http.Server{
		Addr:              addr,
		Handler:           router.New(healthController),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("工作流服务监听 %s", addr)
	return server.ListenAndServe()
}
