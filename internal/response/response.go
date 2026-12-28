package response

import "github.com/gin-gonic/gin"

type baseResponse struct {
	Code   string `json:"code"`
	Data   any    `json:"data"`
	Msg    string `json:"msg"`
	Detail string `json:"detail"`
}

// Success 使用工作台约定的成功码，HTTP 状态由调用方指定。
func Success(c *gin.Context, status int, data any) {
	if data == nil {
		data = struct{}{}
	}
	c.JSON(status, baseResponse{Code: "200", Data: data})
}

// Error 写入稳定的错误码和可展示的消息。
func Error(c *gin.Context, status int, code, msg string) {
	c.JSON(status, baseResponse{Code: code, Data: struct{}{}, Msg: msg})
}
