package response

type CreateTaskResponse struct {
	ThreadID string `json:"threadId"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
}
