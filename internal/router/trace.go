package router

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"wf_ollama/trace"
)

func traceRequest(c *gin.Context) {
	startedAt := time.Now()
	ctx, traceID := trace.Ensure(c.Request.Context())
	c.Request = c.Request.WithContext(ctx)
	c.Header(trace.Header, traceID)

	c.Next()

	log.Printf("HTTP response: trace_id=%s method=%s path=%q status=%d duration=%s",
		traceID, c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(startedAt))
}
