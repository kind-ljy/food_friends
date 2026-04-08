// Package model 定义数据模型。
package model

import (
	"time"
)

// User 用户模型。
type User struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	Username     string      `gorm:"uniqueIndex;size:32;not null" json:"username"`
	PasswordHash string      `gorm:"size:128;not null" json:"-"`
	Nickname     string      `gorm:"size:32" json:"nickname"`
	Avatar       string      `gorm:"size:256" json:"avatar"`
	Gender       string      `gorm:"size:10" json:"gender"`      // male/female/other
	AgeGroup     string      `gorm:"size:10" json:"age_group"`   // 00后/95后/90后/85后/80后
	Tags         StringArray `gorm:"type:text" json:"tags"`      // 个人标签
	Bio          string      `gorm:"size:256" json:"bio"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// ValidGenders 支持的性别选项。
var ValidGenders = map[string]string{
	"male": "男", "female": "女", "other": "保密",
}

// ValidAgeGroups 支持的年龄段。
var ValidAgeGroups = []string{"00后", "95后", "90后", "85后", "80后"}

// ValidUserTags 支持的个人标签。
var ValidUserTags = []string{
	"社恐友好", "话多型", "AA制", "我请客", "拍照搭子",
	"吃货本货", "养生党", "无辣不欢", "甜食爱好者", "深夜食堂",
	"工作日午餐", "周末探店", "一人食也OK", "大胃王", "减脂餐",
}

// DefaultAvatars 默认头像列表（emoji 风格）。
var DefaultAvatars = []string{
	"🍕", "🍜", "🍣", "🍔", "🌮", "🍰",
	"🥗", "🍗", "🧁", "🍩", "🥘", "🍱",
}

// UserPublic 用户公开信息（脱敏）。
type UserPublic struct {
	ID       uint        `json:"id"`
	Nickname string      `json:"nickname"`
	Avatar   string      `json:"avatar"`
	Gender   string      `json:"gender"`
	AgeGroup string      `json:"age_group"`
	Tags     StringArray `json:"tags"`
	Bio      string      `json:"bio"`
}

// ToPublic 将完整用户信息转为公开信息。
func (u *User) ToPublic() UserPublic {
	return UserPublic{
		ID:       u.ID,
		Nickname: u.Nickname,
		Avatar:   u.Avatar,
		Gender:   u.Gender,
		AgeGroup: u.AgeGroup,
		Tags:     u.Tags,
		Bio:      u.Bio,
	}
}
