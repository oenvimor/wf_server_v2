package main

import (
	"log"

	"wf_server_v2/internal/bootstrap"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	app, err := bootstrap.New()
	if err != nil {
		return err
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Printf("关闭应用资源失败：%v", err)
		}
	}()

	log.Printf("工作流服务监听 %s", app.Server.Addr)
	return app.Server.ListenAndServe()
}
