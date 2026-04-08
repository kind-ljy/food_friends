package repository

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/food-friends/backend/internal/model"
)

// PreferenceRepository 口味偏好数据访问。
type PreferenceRepository struct {
	db *gorm.DB
}

// NewPreferenceRepository 创建 PreferenceRepository。
func NewPreferenceRepository(db *gorm.DB) *PreferenceRepository {
	return &PreferenceRepository{db: db}
}

// Upsert 创建或更新口味偏好。
func (r *PreferenceRepository) Upsert(pref *model.FoodPreference) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"cuisine_types", "spicy_level", "dietary_restrictions", "budget_min", "budget_max"}),
	}).Create(pref).Error; err != nil {
		return fmt.Errorf("upsert preference: %w", err)
	}
	return nil
}

// GetByUserID 根据用户 ID 获取偏好。
func (r *PreferenceRepository) GetByUserID(userID uint) (*model.FoodPreference, error) {
	var pref model.FoodPreference
	if err := r.db.Where("user_id = ?", userID).First(&pref).Error; err != nil {
		return nil, fmt.Errorf("get preference by user id: %w", err)
	}
	return &pref, nil
}
