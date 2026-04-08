package model

import (
	"time"
)

// ConversationType 会话类型。
type ConversationType string

const (
	ConversationGroup   ConversationType = "group"
	ConversationPrivate ConversationType = "private"
)

// Conversation 聊天会话。
type Conversation struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	Type      ConversationType `gorm:"size:10;not null" json:"type"`
	PostID    uint             `gorm:"index" json:"post_id"`
	CreatedAt time.Time        `json:"created_at"`
}

// ConversationMember 会话成员。
type ConversationMember struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ConversationID uint      `gorm:"index;not null" json:"conversation_id"`
	UserID         uint      `gorm:"index;not null" json:"user_id"`
	User           User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	JoinedAt       time.Time `json:"joined_at"`
}

// MessageType 消息类型。
type MessageType string

const (
	MessageText  MessageType = "text"
	MessageImage MessageType = "image"
)

// Message 聊天消息。
type Message struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	ConversationID uint        `gorm:"index;not null" json:"conversation_id"`
	SenderID       uint        `gorm:"index;not null" json:"sender_id"`
	Sender         User        `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
	Content        string      `gorm:"size:1000;not null" json:"content"`
	Type           MessageType `gorm:"size:10;default:text" json:"type"`
	CreatedAt      time.Time   `json:"created_at"`
}
