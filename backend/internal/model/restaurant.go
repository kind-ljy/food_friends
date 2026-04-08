package model

// Restaurant 餐厅信息。
type Restaurant struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Name        string  `gorm:"size:100;not null;index" json:"name"`
	CuisineType string  `gorm:"size:20;index" json:"cuisine_type"`
	Address     string  `gorm:"size:200" json:"address"`
	Latitude    float64 `gorm:"index" json:"latitude"`
	Longitude   float64 `gorm:"index" json:"longitude"`
	Phone       string  `gorm:"size:20" json:"phone"`
	AvgPrice    int     `json:"avg_price"`
	Rating      float64 `gorm:"default:0" json:"rating"`
	TotalRatings int    `gorm:"default:0" json:"total_ratings"`
	PhotoURL    string  `gorm:"size:256" json:"photo_url"`
}

// MatchRecommendation 匹配推荐记录。
type MatchRecommendation struct {
	ID              uint    `gorm:"primaryKey" json:"id"`
	UserID          uint    `gorm:"index;not null" json:"user_id"`
	RecommendedUID  uint    `gorm:"index;not null" json:"recommended_uid"`
	RecommendedUser User    `gorm:"foreignKey:RecommendedUID" json:"recommended_user,omitempty"`
	Score           float64 `json:"score"`
	Reason          string  `gorm:"size:200" json:"reason"`
	Status          string  `gorm:"size:10;default:pending" json:"status"` // pending/liked/passed
}
