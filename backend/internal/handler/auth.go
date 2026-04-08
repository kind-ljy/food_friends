package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/pkg/jwt"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/service"
)

// AuthHandler 认证请求处理器。
type AuthHandler struct {
	authService *service.AuthService
	jwtGen      *jwt.Generator
}

// NewAuthHandler 创建 AuthHandler。
func NewAuthHandler(authService *service.AuthService, jwtGen *jwt.Generator) *AuthHandler {
	return &AuthHandler{authService: authService, jwtGen: jwtGen}
}

// Register 用户注册。
func (h *AuthHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.authService.Register(req)
	if err != nil {
		response.Error(c, http.StatusConflict, err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
	})
}

// Login 用户登录。
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.authService.Login(req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	token, err := h.jwtGen.Generate(user.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "generate token failed")
		return
	}

	response.Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
		},
	})
}
