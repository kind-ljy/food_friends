// Package response 提供统一的 HTTP 响应格式。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// R 统一响应结构。
type R struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Success 返回成功响应。
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, R{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Error 返回错误响应。
func Error(c *gin.Context, httpCode int, message string) {
	c.JSON(httpCode, R{
		Code:    httpCode,
		Message: message,
	})
}

// BadRequest 返回 400 错误。
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// Unauthorized 返回 401 错误。
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden 返回 403 错误。
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message)
}

// NotFound 返回 404 错误。
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}
