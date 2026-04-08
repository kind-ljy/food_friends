package model

import (
	"time"
)

// Review 约饭评价。
type Review struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	PostID        uint      `gorm:"index;not null" json:"post_id"`
	ReviewerID    uint      `gorm:"index;not null" json:"reviewer_id"`
	Reviewer      User      `gorm:"foreignKey:ReviewerID" json:"reviewer,omitempty"`
	RevieweeID    uint      `gorm:"index;not null" json:"reviewee_id"`
	Reviewee      User      `gorm:"foreignKey:RevieweeID" json:"reviewee,omitempty"`
	Punctuality   int       `gorm:"not null" json:"punctuality"`   // 1-5 准时
	Personality   int       `gorm:"not null" json:"personality"`   // 1-5 有趣
	Compatibility int       `gorm:"not null" json:"compatibility"` // 1-5 合拍
	Comment       string    `gorm:"size:500" json:"comment"`
	CreatedAt     time.Time `json:"created_at"`
}

// CheckIn 美食打卡。
type CheckIn struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	PostID       uint      `gorm:"index" json:"post_id"`
	RestaurantName string  `gorm:"size:100;not null" json:"restaurant_name"`
	CuisineType  string    `gorm:"size:20" json:"cuisine_type"`
	LocationName string    `gorm:"size:100" json:"location_name"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	PhotoURL     string    `gorm:"size:256" json:"photo_url"`
	Note         string    `gorm:"size:500" json:"note"`
	Rating       int       `gorm:"default:5" json:"rating"` // 1-5
	CreatedAt    time.Time `json:"created_at"`
}

// UserLevel 饭搭子等级。
type UserLevel struct {
	ID             uint `gorm:"primaryKey" json:"id"`
	UserID         uint `gorm:"uniqueIndex;not null" json:"user_id"`
	TotalDinings   int  `gorm:"default:0" json:"total_dinings"`   // 约饭总次数
	TotalCheckIns  int  `gorm:"default:0" json:"total_check_ins"` // 打卡次数
	TotalReviews   int  `gorm:"default:0" json:"total_reviews"`   // 评价次数
	AvgPunctuality float64 `gorm:"default:0" json:"avg_punctuality"`
	AvgPersonality float64 `gorm:"default:0" json:"avg_personality"`
	AvgCompatibility float64 `gorm:"default:0" json:"avg_compatibility"`
	Level          int  `gorm:"default:1" json:"level"`       // 等级 1-10
	Experience     int  `gorm:"default:0" json:"experience"`  // 经验值
}

// LevelName 根据等级返回称号。
func (l *UserLevel) LevelName() string {
	names := map[int]string{
		1: "饭圈新人", 2: "约饭达人", 3: "美食探索者",
		4: "社交美食家", 5: "饭搭子之星", 6: "美食社交大师",
		7: "约饭传奇", 8: "美食领袖", 9: "饭搭子王者", 10: "美食之神",
	}
	if name, ok := names[l.Level]; ok {
		return name
	}
	return "饭圈新人"
}

// ExpForNextLevel 升级所需经验值。
func ExpForNextLevel(level int) int {
	return level * 100
}
