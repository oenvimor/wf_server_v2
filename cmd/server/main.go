package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"wf_common/trace"
	"wf_server_v2/internal/bootstrap"
)

func main() {
	file, err := openStartupLog(time.Now(), os.Getenv("WF_V2_LOG_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	output := io.MultiWriter(os.Stderr, file)
	log.SetOutput(output)
	gin.DefaultWriter = output
	gin.DefaultErrorWriter = output
	log.Printf("日志文件 %s", file.Name())
	if err := run(); err != nil {
		log.Print(fmt.Errorf("启动或运行服务失败：%w", err))
		_ = file.Close()
		os.Exit(1)
	}
	_ = file.Close()
}

func openStartupLog(startedAt time.Time, configuredPath string) (*os.File, error) {
	directory, prefix, extension := "logs", "", ".log"
	if configuredPath != "" {
		directory = filepath.Dir(configuredPath)
		base := filepath.Base(configuredPath)
		extension = filepath.Ext(base)
		prefix = base[:len(base)-len(extension)] + "-"
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	stem := prefix + startedAt.Format("200601021504")
	for i := 1; ; i++ {
		name := stem
		if i > 1 {
			name = fmt.Sprintf("%s-%d", stem, i)
		}
		file, err := os.OpenFile(filepath.Join(directory, name+extension), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if !errors.Is(err, os.ErrExist) {
			return file, err
		}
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
