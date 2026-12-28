package httpadapter

import "github.com/gin-gonic/gin"

// errorResponse is the format every API error uses.
type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, errorResponse{
		Error: errorBody{Code: code, Message: message, Details: map[string]any{}},
	})
}
