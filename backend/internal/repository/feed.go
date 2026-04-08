package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// FeedRepository 动态数据访问。
type FeedRepository struct {
	db *gorm.DB
}

// NewFeedRepository 创建 FeedRepository。
func NewFeedRepository(db *gorm.DB) *FeedRepository {
	return &FeedRepository{db: db}
}

// Create 创建动态。
func (r *FeedRepository) Create(feed *model.Feed) error {
	if err := r.db.Create(feed).Error; err != nil {
		return fmt.Errorf("create feed: %w", err)
	}
	return nil
}

// List 动态列表（全站/关注）。
func (r *FeedRepository) List(page, pageSize int) ([]model.Feed, error) {
	var feeds []model.Feed
	offset := (page - 1) * pageSize
	if err := r.db.Preload("User").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&feeds).Error; err != nil {
		return nil, fmt.Errorf("list feeds: %w", err)
	}
	return feeds, nil
}

// ListByUser 用户的动态。
func (r *FeedRepository) ListByUser(userID uint) ([]model.Feed, error) {
	var feeds []model.Feed
	if err := r.db.Preload("User").Where("user_id = ?", userID).Order("created_at DESC").Find(&feeds).Error; err != nil {
		return nil, fmt.Errorf("list user feeds: %w", err)
	}
	return feeds, nil
}

// GetByID 获取动态。
func (r *FeedRepository) GetByID(id uint) (*model.Feed, error) {
	var feed model.Feed
	if err := r.db.Preload("User").First(&feed, id).Error; err != nil {
		return nil, fmt.Errorf("get feed: %w", err)
	}
	return &feed, nil
}

// IncrementLikes 点赞+1。
func (r *FeedRepository) IncrementLikes(id uint) error {
	return r.db.Model(&model.Feed{}).Where("id = ?", id).Update("likes", gorm.Expr("likes + 1")).Error
}

// DecrementLikes 取消点赞-1。
func (r *FeedRepository) DecrementLikes(id uint) error {
	return r.db.Model(&model.Feed{}).Where("id = ?", id).Update("likes", gorm.Expr("CASE WHEN likes > 0 THEN likes - 1 ELSE 0 END")).Error
}

// IncrementComments 评论数+1。
func (r *FeedRepository) IncrementComments(id uint) error {
	return r.db.Model(&model.Feed{}).Where("id = ?", id).Update("comments", gorm.Expr("comments + 1")).Error
}

// HasLiked 检查用户是否点赞。
func (r *FeedRepository) HasLiked(feedID, userID uint) bool {
	var count int64
	r.db.Model(&model.FeedLike{}).Where("feed_id = ? AND user_id = ?", feedID, userID).Count(&count)
	return count > 0
}

// Like 点赞。
func (r *FeedRepository) Like(feedID, userID uint) error {
	return r.db.Create(&model.FeedLike{FeedID: feedID, UserID: userID, CreatedAt: time.Now()}).Error
}

// Unlike 取消点赞。
func (r *FeedRepository) Unlike(feedID, userID uint) error {
	return r.db.Where("feed_id = ? AND user_id = ?", feedID, userID).Delete(&model.FeedLike{}).Error
}

// CreateComment 创建评论。
func (r *FeedRepository) CreateComment(comment *model.FeedComment) error {
	return r.db.Create(comment).Error
}

// ListComments 获取评论列表。
func (r *FeedRepository) ListComments(feedID uint) ([]model.FeedComment, error) {
	var comments []model.FeedComment
	if err := r.db.Preload("User").Where("feed_id = ?", feedID).Order("created_at ASC").Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

// BuddyRepository 饭友数据访问。
type BuddyRepository struct {
	db *gorm.DB
}

// NewBuddyRepository 创建 BuddyRepository。
func NewBuddyRepository(db *gorm.DB) *BuddyRepository {
	return &BuddyRepository{db: db}
}

// AddBuddy 添加饭友（双向）。
func (r *BuddyRepository) AddBuddy(userID, buddyID uint) error {
	now := time.Now()
	r.db.FirstOrCreate(&model.FoodBuddy{UserID: userID, BuddyID: buddyID, CreatedAt: now}, "user_id = ? AND buddy_id = ?", userID, buddyID)
	r.db.FirstOrCreate(&model.FoodBuddy{UserID: buddyID, BuddyID: userID, CreatedAt: now}, "user_id = ? AND buddy_id = ?", buddyID, userID)
	return nil
}

// RemoveBuddy 移除饭友（双向）。
func (r *BuddyRepository) RemoveBuddy(userID, buddyID uint) error {
	r.db.Where("user_id = ? AND buddy_id = ?", userID, buddyID).Delete(&model.FoodBuddy{})
	r.db.Where("user_id = ? AND buddy_id = ?", buddyID, userID).Delete(&model.FoodBuddy{})
	return nil
}

// IsBuddy 检查是否是饭友。
func (r *BuddyRepository) IsBuddy(userID, buddyID uint) bool {
	var count int64
	r.db.Model(&model.FoodBuddy{}).Where("user_id = ? AND buddy_id = ?", userID, buddyID).Count(&count)
	return count > 0
}

// ListBuddies 获取饭友列表。
func (r *BuddyRepository) ListBuddies(userID uint) ([]model.FoodBuddy, error) {
	var buddies []model.FoodBuddy
	if err := r.db.Preload("Buddy").Where("user_id = ?", userID).Order("dining_count DESC").Find(&buddies).Error; err != nil {
		return nil, err
	}
	return buddies, nil
}

// CountBuddies 饭友数。
func (r *BuddyRepository) CountBuddies(userID uint) int64 {
	var count int64
	r.db.Model(&model.FoodBuddy{}).Where("user_id = ?", userID).Count(&count)
	return count
}

// IncrementDiningCount 共同约饭次数+1。
func (r *BuddyRepository) IncrementDiningCount(userID, buddyID uint) {
	r.db.Model(&model.FoodBuddy{}).Where("user_id = ? AND buddy_id = ?", userID, buddyID).Update("dining_count", gorm.Expr("dining_count + 1"))
	r.db.Model(&model.FoodBuddy{}).Where("user_id = ? AND buddy_id = ?", buddyID, userID).Update("dining_count", gorm.Expr("dining_count + 1"))
}
