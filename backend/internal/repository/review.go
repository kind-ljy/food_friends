package repository

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/food-friends/backend/internal/model"
)

// ReviewRepository 评价数据访问。
type ReviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository 创建 ReviewRepository。
func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create 创建评价。
func (r *ReviewRepository) Create(review *model.Review) error {
	if err := r.db.Create(review).Error; err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	return nil
}

// GetByPostAndReviewer 获取指定帖子中指定评价人的评价。
func (r *ReviewRepository) GetByPostAndReviewer(postID, reviewerID, revieweeID uint) (*model.Review, error) {
	var review model.Review
	if err := r.db.Where("post_id = ? AND reviewer_id = ? AND reviewee_id = ?", postID, reviewerID, revieweeID).First(&review).Error; err != nil {
		return nil, fmt.Errorf("get review: %w", err)
	}
	return &review, nil
}

// ListByReviewee 获取被评价人的所有评价。
func (r *ReviewRepository) ListByReviewee(revieweeID uint) ([]model.Review, error) {
	var reviews []model.Review
	if err := r.db.Preload("Reviewer").Where("reviewee_id = ?", revieweeID).Order("created_at DESC").Find(&reviews).Error; err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	return reviews, nil
}

// ListByPost 获取帖子的所有评价。
func (r *ReviewRepository) ListByPost(postID uint) ([]model.Review, error) {
	var reviews []model.Review
	if err := r.db.Preload("Reviewer").Preload("Reviewee").Where("post_id = ?", postID).Find(&reviews).Error; err != nil {
		return nil, fmt.Errorf("list reviews by post: %w", err)
	}
	return reviews, nil
}

// HasReviewed 检查是否已评价过。
func (r *ReviewRepository) HasReviewed(postID, reviewerID, revieweeID uint) bool {
	var count int64
	r.db.Model(&model.Review{}).Where("post_id = ? AND reviewer_id = ? AND reviewee_id = ?", postID, reviewerID, revieweeID).Count(&count)
	return count > 0
}

// CheckInRepository 打卡数据访问。
type CheckInRepository struct {
	db *gorm.DB
}

// NewCheckInRepository 创建 CheckInRepository。
func NewCheckInRepository(db *gorm.DB) *CheckInRepository {
	return &CheckInRepository{db: db}
}

// Create 创建打卡。
func (r *CheckInRepository) Create(checkIn *model.CheckIn) error {
	if err := r.db.Create(checkIn).Error; err != nil {
		return fmt.Errorf("create check-in: %w", err)
	}
	return nil
}

// ListByUser 获取用户的打卡列表。
func (r *CheckInRepository) ListByUser(userID uint) ([]model.CheckIn, error) {
	var checkIns []model.CheckIn
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&checkIns).Error; err != nil {
		return nil, fmt.Errorf("list check-ins: %w", err)
	}
	return checkIns, nil
}

// UserLevelRepository 用户等级数据访问。
type UserLevelRepository struct {
	db *gorm.DB
}

// NewUserLevelRepository 创建 UserLevelRepository。
func NewUserLevelRepository(db *gorm.DB) *UserLevelRepository {
	return &UserLevelRepository{db: db}
}

// GetOrCreate 获取或创建用户等级。
func (r *UserLevelRepository) GetOrCreate(userID uint) (*model.UserLevel, error) {
	var level model.UserLevel
	result := r.db.Where("user_id = ?", userID).First(&level)
	if result.Error != nil {
		level = model.UserLevel{UserID: userID, Level: 1}
		if err := r.db.Create(&level).Error; err != nil {
			return nil, fmt.Errorf("create user level: %w", err)
		}
	}
	return &level, nil
}

// Update 更新用户等级。
func (r *UserLevelRepository) Update(level *model.UserLevel) error {
	if err := r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"total_dinings", "total_check_ins", "total_reviews", "avg_punctuality", "avg_personality", "avg_compatibility", "level", "experience"}),
	}).Create(level).Error; err != nil {
		return fmt.Errorf("update user level: %w", err)
	}
	return nil
}
