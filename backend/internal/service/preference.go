package service

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// PreferenceService 口味偏好业务逻辑。
type PreferenceService struct {
	prefRepo *repository.PreferenceRepository
}

// NewPreferenceService 创建 PreferenceService。
func NewPreferenceService(prefRepo *repository.PreferenceRepository) *PreferenceService {
	return &PreferenceService{prefRepo: prefRepo}
}

// UpdatePreferenceRequest 更新偏好请求。
type UpdatePreferenceRequest struct {
	CuisineTypes        []string       `json:"cuisine_types" binding:"required,min=1"`
	SpicyLevel          model.SpicyLevel `json:"spicy_level" binding:"min=0,max=4"`
	DietaryRestrictions []string       `json:"dietary_restrictions"`
	BudgetMin           int            `json:"budget_min" binding:"min=0"`
	BudgetMax           int            `json:"budget_max" binding:"min=0"`
}

// UpdatePreference 更新口味偏好。
func (s *PreferenceService) UpdatePreference(userID uint, req UpdatePreferenceRequest) (*model.FoodPreference, error) {
	for _, c := range req.CuisineTypes {
		if !model.ValidCuisineTypes[c] {
			return nil, fmt.Errorf("invalid cuisine type: %s", c)
		}
	}

	for _, d := range req.DietaryRestrictions {
		if !model.ValidDietaryRestrictions[d] {
			return nil, fmt.Errorf("invalid dietary restriction: %s", d)
		}
	}

	if req.BudgetMax > 0 && req.BudgetMin > req.BudgetMax {
		return nil, errors.New("budget_min cannot be greater than budget_max")
	}

	pref := &model.FoodPreference{
		UserID:              userID,
		CuisineTypes:        model.StringArray(req.CuisineTypes),
		SpicyLevel:          req.SpicyLevel,
		DietaryRestrictions: model.StringArray(req.DietaryRestrictions),
		BudgetMin:           req.BudgetMin,
		BudgetMax:           req.BudgetMax,
	}

	if err := s.prefRepo.Upsert(pref); err != nil {
		return nil, err
	}

	return pref, nil
}

// GetPreference 获取口味偏好。
func (s *PreferenceService) GetPreference(userID uint) (*model.FoodPreference, error) {
	pref, err := s.prefRepo.GetByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("preference not set")
		}
		return nil, err
	}
	return pref, nil
}
