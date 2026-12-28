package main

import (
	"context"
	"log"

	"wf_common/trace"
	"wf_server_v2/internal/bootstrap"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_, traceID := trace.Ensure(context.Background())
	app, err := bootstrap.New()
	if err != nil {
		return err
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Printf("trace_id=%s 关闭应用资源失败：%v", traceID, err)
		}
	}()

	log.Printf("trace_id=%s 工作流服务监听 %s", traceID, app.Server.Addr)
	return app.Server.ListenAndServe()
}
