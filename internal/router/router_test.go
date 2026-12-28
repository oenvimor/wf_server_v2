package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"wf_server_v2/internal/controller"
	"wf_server_v2/internal/service"
)

func TestRouterErrorResponses(t *testing.T) {
	engine := New(nil, controller.NewTask(service.NewTask(nil, nil, nil)))
	tests := []struct {
		method string
		path   string
		status int
		code   string
	}{
		{http.MethodGet, "/api/missing", http.StatusNotFound, "not_found"},
		{http.MethodGet, "/api/tasks", http.StatusMethodNotAllowed, "method_not_allowed"},
	}
	for _, tt := range tests {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(tt.method, tt.path, nil))
		if response.Code != tt.status {
			t.Fatalf("%s %s 状态码为 %d，期望 %d", tt.method, tt.path, response.Code, tt.status)
		}
		var result struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Code != tt.code {
			t.Fatalf("%s %s 错误码为 %q，期望 %q", tt.method, tt.path, result.Code, tt.code)
		}
	}
}
