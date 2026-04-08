package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/service"
)

// ReviewHandler 评价请求处理器。
type ReviewHandler struct {
	reviewService  *service.ReviewService
	checkInService *service.CheckInService
	levelService   *service.LevelService
}

// NewReviewHandler 创建 ReviewHandler。
func NewReviewHandler(rs *service.ReviewService, cs *service.CheckInService, ls *service.LevelService) *ReviewHandler {
	return &ReviewHandler{reviewService: rs, checkInService: cs, levelService: ls}
}

// CreateReview 创建评价。
func (h *ReviewHandler) CreateReview(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	review, err := h.reviewService.CreateReview(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": review})
}

// GetReviewsByUser 获取用户收到的评价。
func (h *ReviewHandler) GetReviewsByUser(c *gin.Context) {
	uid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	reviews, err := h.reviewService.GetReviewsByUser(uint(uid))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, reviews)
}

// GetReviewsByPost 获取帖子的评价。
func (h *ReviewHandler) GetReviewsByPost(c *gin.Context) {
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	reviews, err := h.reviewService.GetReviewsByPost(uint(postID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, reviews)
}

// CreateCheckIn 创建打卡。
func (h *ReviewHandler) CreateCheckIn(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.CreateCheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	checkIn, err := h.checkInService.CreateCheckIn(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": checkIn})
}

// GetMyCheckIns 获取我的打卡。
func (h *ReviewHandler) GetMyCheckIns(c *gin.Context) {
	userID := middleware.GetUserID(c)

	checkIns, err := h.checkInService.GetCheckIns(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, checkIns)
}

// GetUserCheckIns 获取指定用户的打卡。
func (h *ReviewHandler) GetUserCheckIns(c *gin.Context) {
	uid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	checkIns, err := h.checkInService.GetCheckIns(uint(uid))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, checkIns)
}

// GetMyLevel 获取我的等级。
func (h *ReviewHandler) GetMyLevel(c *gin.Context) {
	userID := middleware.GetUserID(c)

	level, name, err := h.levelService.GetUserLevel(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"level":      level,
		"level_name": name,
		"next_exp":   model.ExpForNextLevel(level.Level),
	})
}

// GetUserLevel 获取指定用户等级。
func (h *ReviewHandler) GetUserLevel(c *gin.Context) {
	uid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	level, name, err := h.levelService.GetUserLevel(uint(uid))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"level":      level,
		"level_name": name,
		"next_exp":   model.ExpForNextLevel(level.Level),
	})
}
