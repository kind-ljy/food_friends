package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// ChatService 聊天业务逻辑。
type ChatService struct {
	convRepo *repository.ConversationRepository
	msgRepo  *repository.MessageRepository
}

// NewChatService 创建 ChatService。
func NewChatService(convRepo *repository.ConversationRepository, msgRepo *repository.MessageRepository) *ChatService {
	return &ChatService{convRepo: convRepo, msgRepo: msgRepo}
}

// CreateGroupChat 为帖子创建群聊。
func (s *ChatService) CreateGroupChat(postID uint, memberIDs []uint) (*model.Conversation, error) {
	if existing, _ := s.convRepo.GetByPostID(postID); existing != nil {
		return existing, nil
	}

	conv := &model.Conversation{
		Type:      model.ConversationGroup,
		PostID:    postID,
		CreatedAt: time.Now(),
	}
	if err := s.convRepo.Create(conv); err != nil {
		return nil, err
	}

	for _, uid := range memberIDs {
		if err := s.convRepo.AddMember(conv.ID, uid); err != nil {
			return nil, fmt.Errorf("add member %d: %w", uid, err)
		}
	}

	return conv, nil
}

// GetOrCreatePrivateChat 获取或创建私聊。
func (s *ChatService) GetOrCreatePrivateChat(userA, userB uint) (*model.Conversation, error) {
	convs, err := s.convRepo.ListByUser(userA)
	if err != nil {
		return nil, err
	}

	for _, c := range convs {
		if c.Type != model.ConversationPrivate {
			continue
		}
		if s.convRepo.IsMember(c.ID, userB) {
			return &c, nil
		}
	}

	conv := &model.Conversation{
		Type:      model.ConversationPrivate,
		CreatedAt: time.Now(),
	}
	if err := s.convRepo.Create(conv); err != nil {
		return nil, err
	}

	if err := s.convRepo.AddMember(conv.ID, userA); err != nil {
		return nil, err
	}
	if err := s.convRepo.AddMember(conv.ID, userB); err != nil {
		return nil, err
	}

	return conv, nil
}

// SendMessage 发送消息。
func (s *ChatService) SendMessage(convID, senderID uint, content string, msgType model.MessageType) (*model.Message, error) {
	if !s.convRepo.IsMember(convID, senderID) {
		return nil, errors.New("not a member of this conversation")
	}

	if content == "" {
		return nil, errors.New("message content cannot be empty")
	}

	msg := &model.Message{
		ConversationID: convID,
		SenderID:       senderID,
		Content:        content,
		Type:           msgType,
		CreatedAt:      time.Now(),
	}

	if err := s.msgRepo.Create(msg); err != nil {
		return nil, err
	}

	return msg, nil
}

// GetMessages 获取会话消息。
func (s *ChatService) GetMessages(convID, userID uint, page, pageSize int) ([]model.Message, error) {
	if !s.convRepo.IsMember(convID, userID) {
		return nil, errors.New("not a member of this conversation")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 20
	}

	return s.msgRepo.ListByConversation(convID, page, pageSize)
}

// ConversationWithPreview 带最后消息预览的会话。
type ConversationWithPreview struct {
	model.Conversation
	LastMessage *model.Message `json:"last_message,omitempty"`
}

// GetConversations 获取用户的会话列表（带最后消息）。
func (s *ChatService) GetConversations(userID uint) ([]ConversationWithPreview, error) {
	convs, err := s.convRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}

	var ids []uint
	for _, c := range convs {
		ids = append(ids, c.ID)
	}

	lastMsgs := s.msgRepo.GetLastByConversations(ids)

	var result []ConversationWithPreview
	for _, c := range convs {
		result = append(result, ConversationWithPreview{
			Conversation: c,
			LastMessage:  lastMsgs[c.ID],
		})
	}

	return result, nil
}
