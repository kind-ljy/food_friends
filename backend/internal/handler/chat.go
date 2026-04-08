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

// ChatHandler 聊天请求处理器。
type ChatHandler struct {
	chatService *service.ChatService
}

// NewChatHandler 创建 ChatHandler。
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// CreateGroupChat 为帖子创建群聊。
func (h *ChatHandler) CreateGroupChat(c *gin.Context) {
	var req struct {
		PostID    uint   `json:"post_id" binding:"required"`
		MemberIDs []uint `json:"member_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	conv, err := h.chatService.CreateGroupChat(req.PostID, req.MemberIDs)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": conv})
}

// CreatePrivateChat 创建私聊。
func (h *ChatHandler) CreatePrivateChat(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		TargetUserID uint `json:"target_user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	conv, err := h.chatService.GetOrCreatePrivateChat(userID, req.TargetUserID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, conv)
}

// SendMessage 发送消息。
func (h *ChatHandler) SendMessage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	convID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid conversation id")
		return
	}

	var req struct {
		Content string `json:"content" binding:"required"`
		Type    string `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	msgType := model.MessageText
	if req.Type == "image" {
		msgType = model.MessageImage
	}

	msg, err := h.chatService.SendMessage(uint(convID), userID, req.Content, msgType)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": msg})
}

// GetMessages 获取消息列表。
func (h *ChatHandler) GetMessages(c *gin.Context) {
	userID := middleware.GetUserID(c)
	convID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid conversation id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	messages, err := h.chatService.GetMessages(uint(convID), userID, page, pageSize)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, messages)
}

// GetConversations 获取会话列表。
func (h *ChatHandler) GetConversations(c *gin.Context) {
	userID := middleware.GetUserID(c)

	convs, err := h.chatService.GetConversations(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, convs)
}
