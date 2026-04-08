package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// PostRepository 帖子数据访问。
type PostRepository struct {
	db *gorm.DB
}

// NewPostRepository 创建 PostRepository。
func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create 创建帖子。
func (r *PostRepository) Create(post *model.Post) error {
	if err := r.db.Create(post).Error; err != nil {
		return fmt.Errorf("create post: %w", err)
	}
	return nil
}

// GetByID 根据 ID 获取帖子（含作者信息）。
func (r *PostRepository) GetByID(id uint) (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Author").First(&post, id).Error; err != nil {
		return nil, fmt.Errorf("get post by id: %w", err)
	}
	return &post, nil
}

// PostListParams 帖子列表查询参数。
type PostListParams struct {
	CuisineType string
	Status      string
	Page        int
	PageSize    int
	SortBy      string // time, match
}

// List 帖子列表。
func (r *PostRepository) List(params PostListParams) ([]model.Post, int64, error) {
	query := r.db.Model(&model.Post{}).Preload("Author")

	if params.CuisineType != "" {
		query = query.Where("cuisine_type = ?", params.CuisineType)
	}
	if params.Status != "" && params.Status != "all" {
		query = query.Where("status = ?", params.Status)
	} else if params.Status == "" {
		query = query.Where("status = ?", model.PostStatusOpen)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count posts: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	var posts []model.Post
	if err := query.Order("created_at DESC").Offset(offset).Limit(params.PageSize).Find(&posts).Error; err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}

	return posts, total, nil
}

// ListByAuthor 查询指定作者的帖子。
func (r *PostRepository) ListByAuthor(authorID uint) ([]model.Post, error) {
	var posts []model.Post
	if err := r.db.Where("author_id = ?", authorID).Order("created_at DESC").Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("list posts by author: %w", err)
	}
	return posts, nil
}

// Update 更新帖子。
func (r *PostRepository) Update(post *model.Post) error {
	if err := r.db.Save(post).Error; err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return nil
}

// Delete 软删除帖子。
func (r *PostRepository) Delete(id uint) error {
	if err := r.db.Delete(&model.Post{}, id).Error; err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	return nil
}

// ExpireOldPosts 查出已过用餐时间但仍 open/full 的帖子 ID，逐个更新为 expired。
func (r *PostRepository) ExpireOldPosts() ([]uint, error) {
	var ids []uint
	if err := r.db.Model(&model.Post{}).
		Where("dining_time < ? AND status IN ?", time.Now(), []string{string(model.PostStatusOpen), string(model.PostStatusFull)}).
		Pluck("id", &ids).Error; err != nil {
		return nil, fmt.Errorf("find expired posts: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	if err := r.db.Model(&model.Post{}).Where("id IN ?", ids).Update("status", model.PostStatusExpired).Error; err != nil {
		return nil, fmt.Errorf("expire posts: %w", err)
	}
	return ids, nil
}

// ListByIDs 根据 ID 列表查询帖子。
func (r *PostRepository) ListByIDs(ids []uint) ([]model.Post, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var posts []model.Post
	if err := r.db.Preload("Author").Where("id IN ?", ids).Order("dining_time DESC").Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("list posts by ids: %w", err)
	}
	return posts, nil
}
