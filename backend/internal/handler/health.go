// Package handler 提供 HTTP 请求处理器。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthResponse 健康检查响应。
type HealthResponse struct {
	Status string `json:"status"`
}

// Health 健康检查接口处理器。
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "ok"})
}
