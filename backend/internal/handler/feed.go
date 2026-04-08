package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/service"
)

// FeedHandler 动态+饭友请求处理器。
type FeedHandler struct {
	feedService  *service.FeedService
	buddyService *service.BuddyService
}

// NewFeedHandler 创建 FeedHandler。
func NewFeedHandler(fs *service.FeedService, bs *service.BuddyService) *FeedHandler {
	return &FeedHandler{feedService: fs, buddyService: bs}
}

// CreateFeed 发布动态。
func (h *FeedHandler) CreateFeed(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req service.CreateFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	feed, err := h.feedService.CreateFeed(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": feed})
}

// ListFeeds 动态列表。
func (h *FeedHandler) ListFeeds(c *gin.Context) {
	userID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	feeds, err := h.feedService.ListFeeds(userID, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, feeds)
}

// ListUserFeeds 用户的动态。
func (h *FeedHandler) ListUserFeeds(c *gin.Context) {
	viewerID := middleware.GetUserID(c)
	uid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	feeds, err := h.feedService.ListUserFeeds(uint(uid), viewerID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, feeds)
}

// ToggleLike 点赞/取消。
func (h *FeedHandler) ToggleLike(c *gin.Context) {
	userID := middleware.GetUserID(c)
	feedID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	liked, err := h.feedService.ToggleLike(uint(feedID), userID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, gin.H{"liked": liked})
}

// AddComment 评论。
func (h *FeedHandler) AddComment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	feedID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	comment, err := h.feedService.AddComment(uint(feedID), userID, req.Content)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": comment})
}

// GetComments 评论列表。
func (h *FeedHandler) GetComments(c *gin.Context) {
	feedID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	comments, err := h.feedService.GetComments(uint(feedID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, comments)
}

// ToggleBuddy 添加/移除饭友。
func (h *FeedHandler) ToggleBuddy(c *gin.Context) {
	userID := middleware.GetUserID(c)
	buddyID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	isBuddy, err := h.buddyService.ToggleBuddy(userID, uint(buddyID))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, gin.H{"is_buddy": isBuddy})
}

// ListBuddies 饭友列表。
func (h *FeedHandler) ListBuddies(c *gin.Context) {
	userID := middleware.GetUserID(c)
	buddies, err := h.buddyService.ListBuddies(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"buddies": buddies, "count": h.buddyService.CountBuddies(userID)})
}

// GetBuddyStatus 是否是饭友。
func (h *FeedHandler) GetBuddyStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	buddyID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	response.Success(c, gin.H{"is_buddy": h.buddyService.IsBuddy(userID, uint(buddyID))})
}
