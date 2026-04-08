package model

import (
	"time"
)

// PostStatus 帖子状态。
type PostStatus string

const (
	PostStatusOpen    PostStatus = "open"
	PostStatusFull    PostStatus = "full"
	PostStatusClosed  PostStatus = "closed"
	PostStatusExpired PostStatus = "expired"
)

// Post 约饭帖子。
type Post struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	AuthorID      uint        `gorm:"index;not null" json:"author_id"`
	Author        User        `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Title         string      `gorm:"size:100;not null" json:"title"`
	Description   string      `gorm:"size:500" json:"description"`
	Images        StringArray `gorm:"type:text" json:"images"`
	CuisineType   string      `gorm:"size:20;not null" json:"cuisine_type"`
	LocationName  string      `gorm:"size:100" json:"location_name"`
	Latitude      float64     `json:"latitude"`
	Longitude     float64     `json:"longitude"`
	DiningTime    time.Time   `gorm:"not null" json:"dining_time"`
	MaxPeople     int         `gorm:"not null" json:"max_people"`
	CurrentPeople int         `gorm:"default:1" json:"current_people"`
	Status        PostStatus  `gorm:"size:10;default:open" json:"status"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// ParticipantStatus 参与者状态。
type ParticipantStatus string

const (
	ParticipantPending  ParticipantStatus = "pending"
	ParticipantAccepted ParticipantStatus = "accepted"
	ParticipantRejected ParticipantStatus = "rejected"
)

// PostParticipant 帖子参与者。
type PostParticipant struct {
	ID       uint              `gorm:"primaryKey" json:"id"`
	PostID   uint              `gorm:"index;not null" json:"post_id"`
	UserID   uint              `gorm:"index;not null" json:"user_id"`
	User     User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Status   ParticipantStatus `gorm:"size:10;default:pending" json:"status"`
	JoinedAt time.Time         `json:"joined_at"`
}
