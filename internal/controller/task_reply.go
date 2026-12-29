package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"wf_common/trace"
	"wf_server_v2/internal/response"
)

func (h *Task) StreamReply(c *gin.Context) {
	threadID := strings.TrimSpace(c.Query("threadId"))
	turnID := strings.TrimSpace(c.Query("turnId"))
	if threadID == "" || turnID == "" {
		response.Error(c, http.StatusBadRequest, "invalid_turn", "请提供 threadId 和 turnId")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
	defer cancel()
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	// 活跃轮次优先走 Codex 增量事件，连接较晚时退回 thread/read 的最终正文。
	deltas, _ := h.service.SubscribeReply(threadID, turnID)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var readErr error
	for {
		if ctx.Err() != nil {
			return
		}
		if deltas != nil {
			select {
			case delta, ok := <-deltas:
				if !ok {
					deltas = nil
					continue
				}
				payload, marshalErr := json.Marshal(response.TaskReplyDeltaResponse{
					ThreadID: threadID,
					TurnID:   turnID,
					Text:     delta.Text,
					Status:   "streaming",
				})
				if marshalErr == nil {
					_, marshalErr = fmt.Fprintf(c.Writer, "event:reply_delta\ndata:%s\n\n", payload)
				}
				if marshalErr != nil {
					return
				}
				c.Writer.Flush()
				log.Printf("trace_id=%s thread_id=%s turn_id=%s event=reply_delta text_bytes=%d", trace.ID(ctx), threadID, turnID, len(delta.Text))
				continue
			default:
			}
		}

		text, status, err := h.service.ReadReply(ctx, threadID, turnID)
		if ctx.Err() != nil {
			return
		}
		if err == nil && status != "" {
			payload, err := json.Marshal(response.TaskReplyResponse{ThreadID: threadID, TurnID: turnID, Text: text, Status: status})
			if err == nil {
				_, err = fmt.Fprintf(c.Writer, "event:reply\ndata:%s\n\n", payload)
			}
			if err == nil {
				c.Writer.Flush()
			}
			log.Printf("trace_id=%s thread_id=%s turn_id=%s event=reply status=%s text_bytes=%d error=%v", trace.ID(ctx), threadID, turnID, status, len(text), err)
			return
		}
		if err != nil && readErr != nil {
			log.Printf("trace_id=%s thread_id=%s turn_id=%s 读取会话失败：%v", trace.ID(ctx), threadID, turnID, err)
			c.SSEvent("reply_error", response.TaskReplyErrorResponse{Code: "codex_thread_read_failed", Message: "暂时无法读取 Codex 会话"})
			c.Writer.Flush()
			return
		}
		readErr = err
		if _, err := c.Writer.WriteString(": waiting\n\n"); err != nil {
			return
		}
		c.Writer.Flush()
		select {
		case delta, ok := <-deltas:
			if !ok {
				deltas = nil
				continue
			}
			payload, marshalErr := json.Marshal(response.TaskReplyDeltaResponse{ThreadID: threadID, TurnID: turnID, Text: delta.Text, Status: "streaming"})
			if marshalErr == nil {
				_, marshalErr = fmt.Fprintf(c.Writer, "event:reply_delta\ndata:%s\n\n", payload)
			}
			if marshalErr != nil {
				return
			}
			c.Writer.Flush()
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
