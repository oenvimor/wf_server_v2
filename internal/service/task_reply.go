package service

import (
	"context"
	"encoding/json"
	"strings"
)

type replyThread struct {
	Turns []replyTurn `json:"turns"`
}

type replyTurn struct {
	ID     string      `json:"id"`
	Status string      `json:"status"`
	Items  []replyItem `json:"items"`
}

type replyItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ReadReply 读取指定轮次的最终正文。
func (s *Task) ReadReply(ctx context.Context, threadID, turnID string) (text, status string, err error) {
	result, err := s.codexService.ReadThread(ctx, threadID)
	if err != nil {
		return "", "", err
	}
	var history replyThread
	if err = json.Unmarshal(result.Thread, &history); err != nil {
		return "", "", err
	}
	for _, turn := range history.Turns {
		if turn.ID != turnID {
			continue
		}
		switch turn.Status {
		case "completed", "failed", "interrupted":
			var messages []string
			for _, item := range turn.Items {
				if item.Type == "agentMessage" && item.Text != "" {
					messages = append(messages, item.Text)
				}
			}
			return strings.Join(messages, "\n\n"), turn.Status, nil
		}
		break
	}
	return "", "", nil
}
