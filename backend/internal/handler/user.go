package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/service"
)

// UserHandler 用户请求处理器。
type UserHandler struct {
	userService *service.UserService
	prefService *service.PreferenceService
}

// NewUserHandler 创建 UserHandler。
func NewUserHandler(userService *service.UserService, prefService *service.PreferenceService) *UserHandler {
	return &UserHandler{userService: userService, prefService: prefService}
}

// GetMe 获取当前用户信息。
func (h *UserHandler) GetMe(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.userService.GetByID(userID)
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}
	response.Success(c, user)
}

// UpdateMe 更新当前用户资料。
func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.userService.UpdateProfile(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, user)
}

// GetUser 查看他人资料。
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	user, err := h.userService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}

	response.Success(c, user.ToPublic())
}

// UpdatePreferences 更新口味偏好。
func (h *UserHandler) UpdatePreferences(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.UpdatePreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	pref, err := h.prefService.UpdatePreference(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, pref)
}

// GetPreferences 获取口味偏好。
func (h *UserHandler) GetPreferences(c *gin.Context) {
	userID := middleware.GetUserID(c)

	pref, err := h.prefService.GetPreference(userID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, pref)
}
