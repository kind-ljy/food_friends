package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/repository"
	"github.com/food-friends/backend/internal/service"
)

// PostHandler 帖子请求处理器。
type PostHandler struct {
	postService *service.PostService
	reviewRepo  interface{ HasReviewed(postID, reviewerID, revieweeID uint) bool }
}

// NewPostHandler 创建 PostHandler。
func NewPostHandler(postService *service.PostService, reviewRepo interface{ HasReviewed(postID, reviewerID, revieweeID uint) bool }) *PostHandler {
	return &PostHandler{postService: postService, reviewRepo: reviewRepo}
}

// Create 发布约饭帖。
func (h *PostHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req service.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	post, err := h.postService.CreatePost(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": post})
}

// List 帖子列表。
func (h *PostHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	params := repository.PostListParams{
		CuisineType: c.Query("cuisine_type"),
		Status:      c.Query("status"),
		Page:        page,
		PageSize:    pageSize,
		SortBy:      c.DefaultQuery("sort", "time"),
	}

	posts, total, err := h.postService.ListPosts(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"posts": posts,
		"total": total,
		"page":  page,
	})
}

// Get 帖子详情。
func (h *PostHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	post, participants, err := h.postService.GetPost(uint(id))
	if err != nil {
		response.NotFound(c, "post not found")
		return
	}

	response.Success(c, gin.H{
		"post":         post,
		"participants": participants,
	})
}

// Update 更新帖子。
func (h *PostHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	var req service.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	post, err := h.postService.UpdatePost(uint(postID), userID, req)
	if err != nil {
		if err.Error() == "forbidden: not the author" {
			response.Forbidden(c, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, post)
}

// Delete 删除帖子。
func (h *PostHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	if err := h.postService.DeletePost(uint(postID), userID); err != nil {
		if err.Error() == "forbidden: not the author" {
			response.Forbidden(c, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// Mine 我发布的帖子。
func (h *PostHandler) Mine(c *gin.Context) {
	userID := middleware.GetUserID(c)

	posts, err := h.postService.ListMyPosts(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, posts)
}

// Joined 我参加的帖子。
func (h *PostHandler) Joined(c *gin.Context) {
	userID := middleware.GetUserID(c)

	posts, err := h.postService.ListJoinedPosts(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, posts)
}

// Join 报名参加。
func (h *PostHandler) Join(c *gin.Context) {
	userID := middleware.GetUserID(c)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	if err := h.postService.JoinPost(uint(postID), userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "joined successfully"})
}

// HandleParticipant 处理报名。
func (h *PostHandler) HandleParticipant(c *gin.Context) {
	userID := middleware.GetUserID(c)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid post id")
		return
	}

	uid, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	var req struct {
		Accept bool `json:"accept"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.postService.HandleParticipant(uint(postID), uint(uid), userID, req.Accept); err != nil {
		if err.Error() == "forbidden: not the author" {
			response.Forbidden(c, err.Error())
			return
		}
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// PendingReviews 获取待评价列表。
func (h *PostHandler) PendingReviews(c *gin.Context) {
	userID := middleware.GetUserID(c)
	pending, err := h.postService.ListPendingReviews(userID, h.reviewRepo)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, pending)
}

// Badges 获取未读计数（待处理报名数 + 待评价数）。
func (h *PostHandler) Badges(c *gin.Context) {
	userID := middleware.GetUserID(c)
	pendingJoins, _ := h.postService.CountPendingJoins(userID)
	pendingReviews, _ := h.postService.ListPendingReviews(userID, h.reviewRepo)
	response.Success(c, gin.H{
		"pending_joins":   pendingJoins,
		"pending_reviews": len(pendingReviews),
	})
}
