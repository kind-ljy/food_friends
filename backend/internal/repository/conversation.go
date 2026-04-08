package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// ConversationRepository 会话数据访问。
type ConversationRepository struct {
	db *gorm.DB
}

// NewConversationRepository 创建 ConversationRepository。
func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// Create 创建会话。
func (r *ConversationRepository) Create(conv *model.Conversation) error {
	if err := r.db.Create(conv).Error; err != nil {
		return fmt.Errorf("create conversation: %w", err)
	}
	return nil
}

// GetByID 获取会话。
func (r *ConversationRepository) GetByID(id uint) (*model.Conversation, error) {
	var conv model.Conversation
	if err := r.db.First(&conv, id).Error; err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	return &conv, nil
}

// GetByPostID 根据帖子 ID 获取群聊会话。
func (r *ConversationRepository) GetByPostID(postID uint) (*model.Conversation, error) {
	var conv model.Conversation
	if err := r.db.Where("post_id = ? AND type = ?", postID, model.ConversationGroup).First(&conv).Error; err != nil {
		return nil, fmt.Errorf("get conversation by post: %w", err)
	}
	return &conv, nil
}

// ListByUser 获取用户的所有会话。
func (r *ConversationRepository) ListByUser(userID uint) ([]model.Conversation, error) {
	var convIDs []uint
	if err := r.db.Model(&model.ConversationMember{}).Where("user_id = ?", userID).Pluck("conversation_id", &convIDs).Error; err != nil {
		return nil, fmt.Errorf("list conversation ids: %w", err)
	}
	if len(convIDs) == 0 {
		return nil, nil
	}
	var convs []model.Conversation
	if err := r.db.Where("id IN ?", convIDs).Find(&convs).Error; err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	return convs, nil
}

// AddMember 添加会话成员。
func (r *ConversationRepository) AddMember(convID, userID uint) error {
	member := &model.ConversationMember{
		ConversationID: convID,
		UserID:         userID,
		JoinedAt:       time.Now(),
	}
	if err := r.db.Create(member).Error; err != nil {
		return fmt.Errorf("add conversation member: %w", err)
	}
	return nil
}

// GetMembers 获取会话成员列表。
func (r *ConversationRepository) GetMembers(convID uint) ([]model.ConversationMember, error) {
	var members []model.ConversationMember
	if err := r.db.Preload("User").Where("conversation_id = ?", convID).Find(&members).Error; err != nil {
		return nil, fmt.Errorf("get conversation members: %w", err)
	}
	return members, nil
}

// IsMember 检查用户是否是会话成员。
func (r *ConversationRepository) IsMember(convID, userID uint) bool {
	var count int64
	r.db.Model(&model.ConversationMember{}).Where("conversation_id = ? AND user_id = ?", convID, userID).Count(&count)
	return count > 0
}
