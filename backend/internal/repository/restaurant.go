package repository

import (
	"fmt"
	"math"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// RestaurantRepository 餐厅数据访问。
type RestaurantRepository struct {
	db *gorm.DB
}

// NewRestaurantRepository 创建 RestaurantRepository。
func NewRestaurantRepository(db *gorm.DB) *RestaurantRepository {
	return &RestaurantRepository{db: db}
}

// Create 创建餐厅。
func (r *RestaurantRepository) Create(rest *model.Restaurant) error {
	if err := r.db.Create(rest).Error; err != nil {
		return fmt.Errorf("create restaurant: %w", err)
	}
	return nil
}

// GetByID 获取餐厅。
func (r *RestaurantRepository) GetByID(id uint) (*model.Restaurant, error) {
	var rest model.Restaurant
	if err := r.db.First(&rest, id).Error; err != nil {
		return nil, fmt.Errorf("get restaurant: %w", err)
	}
	return &rest, nil
}

// NearbyParams 附近餐厅查询参数。
type NearbyParams struct {
	Latitude    float64
	Longitude   float64
	RadiusKM    float64
	CuisineType string
	Page        int
	PageSize    int
}

// ListNearby 查询附近餐厅（简易距离计算）。
func (r *RestaurantRepository) ListNearby(params NearbyParams) ([]model.Restaurant, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 50 {
		params.PageSize = 20
	}
	if params.RadiusKM <= 0 {
		params.RadiusKM = 5
	}

	// 粗略经纬度范围过滤（1度约111km）
	latDelta := params.RadiusKM / 111.0
	lngDelta := params.RadiusKM / (111.0 * math.Cos(params.Latitude*math.Pi/180.0))

	query := r.db.Where(
		"latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?",
		params.Latitude-latDelta, params.Latitude+latDelta,
		params.Longitude-lngDelta, params.Longitude+lngDelta,
	)

	if params.CuisineType != "" {
		query = query.Where("cuisine_type = ?", params.CuisineType)
	}

	var restaurants []model.Restaurant
	offset := (params.Page - 1) * params.PageSize
	if err := query.Order("rating DESC").Offset(offset).Limit(params.PageSize).Find(&restaurants).Error; err != nil {
		return nil, fmt.Errorf("list nearby restaurants: %w", err)
	}

	return restaurants, nil
}

// ListByCuisine 按菜系查询餐厅。
func (r *RestaurantRepository) ListByCuisine(cuisineType string, limit int) ([]model.Restaurant, error) {
	var restaurants []model.Restaurant
	if err := r.db.Where("cuisine_type = ?", cuisineType).Order("rating DESC").Limit(limit).Find(&restaurants).Error; err != nil {
		return nil, fmt.Errorf("list by cuisine: %w", err)
	}
	return restaurants, nil
}

// Update 更新餐厅。
func (r *RestaurantRepository) Update(rest *model.Restaurant) error {
	if err := r.db.Save(rest).Error; err != nil {
		return fmt.Errorf("update restaurant: %w", err)
	}
	return nil
}

// RecommendationRepository 推荐记录数据访问。
type RecommendationRepository struct {
	db *gorm.DB
}

// NewRecommendationRepository 创建 RecommendationRepository。
func NewRecommendationRepository(db *gorm.DB) *RecommendationRepository {
	return &RecommendationRepository{db: db}
}

// Create 创建推荐记录。
func (r *RecommendationRepository) Create(rec *model.MatchRecommendation) error {
	if err := r.db.Create(rec).Error; err != nil {
		return fmt.Errorf("create recommendation: %w", err)
	}
	return nil
}

// ListByUser 获取用户的推荐列表（待处理的）。
func (r *RecommendationRepository) ListByUser(userID uint, limit int) ([]model.MatchRecommendation, error) {
	var recs []model.MatchRecommendation
	if err := r.db.Preload("RecommendedUser").Where("user_id = ? AND status = ?", userID, "pending").
		Order("score DESC").Limit(limit).Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("list recommendations: %w", err)
	}
	return recs, nil
}

// UpdateStatus 更新推荐状态。
func (r *RecommendationRepository) UpdateStatus(id uint, status string) error {
	if err := r.db.Model(&model.MatchRecommendation{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		return fmt.Errorf("update recommendation status: %w", err)
	}
	return nil
}

// HasRecommendation 检查是否已有推荐记录。
func (r *RecommendationRepository) HasRecommendation(userID, recommendedUID uint) bool {
	var count int64
	r.db.Model(&model.MatchRecommendation{}).Where("user_id = ? AND recommended_uid = ?", userID, recommendedUID).Count(&count)
	return count > 0
}
