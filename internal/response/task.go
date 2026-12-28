package response

type CreateTaskResponse struct {
	TurnID   string `json:"turnId"`
	ThreadID string `json:"threadId"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
}
