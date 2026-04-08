package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// MessageRepository 消息数据访问。
type MessageRepository struct {
	db *gorm.DB
}

// NewMessageRepository 创建 MessageRepository。
func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// Create 创建消息。
func (r *MessageRepository) Create(msg *model.Message) error {
	if err := r.db.Create(msg).Error; err != nil {
		return fmt.Errorf("create message: %w", err)
	}
	return nil
}

// ListByConversation 获取会话消息列表（分页）。
func (r *MessageRepository) ListByConversation(convID uint, page, pageSize int) ([]model.Message, error) {
	var messages []model.Message
	offset := (page - 1) * pageSize
	if err := r.db.Preload("Sender").Where("conversation_id = ?", convID).
		Order("created_at DESC").Offset(offset).Limit(pageSize).
		Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	return messages, nil
}

// GetLastByConversation 获取会话的最后一条消息。
func (r *MessageRepository) GetLastByConversation(convID uint) (*model.Message, error) {
	var msg model.Message
	if err := r.db.Preload("Sender").Where("conversation_id = ?", convID).
		Order("created_at DESC").First(&msg).Error; err != nil {
		return nil, err
	}
	return &msg, nil
}

// GetLastByConversations 批量获取多个会话的最后一条消息。
func (r *MessageRepository) GetLastByConversations(convIDs []uint) map[uint]*model.Message {
	result := make(map[uint]*model.Message)
	for _, id := range convIDs {
		if msg, err := r.GetLastByConversation(id); err == nil {
			result[id] = msg
		}
	}
	return result
}
