package response

type TaskReplyResponse struct {
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId"`
	Text     string `json:"text"`
	Status   string `json:"status"`
}

type TaskReplyErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
