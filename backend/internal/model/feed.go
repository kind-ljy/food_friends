package model

import "time"

// Feed 动态（美食分享/约饭动态）。
type Feed struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content   string    `gorm:"size:1000;not null" json:"content"`
	Images    StringArray `gorm:"type:text" json:"images"` // 图片 URL 数组
	PostID    uint      `gorm:"index" json:"post_id"`     // 关联的约饭帖
	Location  string    `gorm:"size:100" json:"location"`
	Likes     int       `gorm:"default:0" json:"likes"`
	Comments  int       `gorm:"default:0" json:"comments"`
	CreatedAt time.Time `json:"created_at"`
}

// FeedLike 动态点赞。
type FeedLike struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FeedID    uint      `gorm:"index;not null" json:"feed_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// FeedComment 动态评论。
type FeedComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FeedID    uint      `gorm:"index;not null" json:"feed_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content   string    `gorm:"size:500;not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// FoodBuddy 饭友关系。
type FoodBuddy struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	BuddyID   uint      `gorm:"index;not null" json:"buddy_id"`
	Buddy     User      `gorm:"foreignKey:BuddyID" json:"buddy,omitempty"`
	DiningCount int     `gorm:"default:0" json:"dining_count"` // 一起约饭次数
	CreatedAt time.Time `json:"created_at"`
}
