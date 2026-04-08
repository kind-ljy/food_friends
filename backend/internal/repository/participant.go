package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
)

// ParticipantRepository 参与者数据访问。
type ParticipantRepository struct {
	db *gorm.DB
}

// NewParticipantRepository 创建 ParticipantRepository。
func NewParticipantRepository(db *gorm.DB) *ParticipantRepository {
	return &ParticipantRepository{db: db}
}

// Create 创建参与者记录。
func (r *ParticipantRepository) Create(p *model.PostParticipant) error {
	if err := r.db.Create(p).Error; err != nil {
		return fmt.Errorf("create participant: %w", err)
	}
	return nil
}

// GetByPostAndUser 查找指定帖子中指定用户的参与记录。
func (r *ParticipantRepository) GetByPostAndUser(postID, userID uint) (*model.PostParticipant, error) {
	var p model.PostParticipant
	if err := r.db.Where("post_id = ? AND user_id = ?", postID, userID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("get participant: %w", err)
	}
	return &p, nil
}

// ListByPost 获取帖子的参与者列表（含用户信息）。
func (r *ParticipantRepository) ListByPost(postID uint) ([]model.PostParticipant, error) {
	var participants []model.PostParticipant
	if err := r.db.Preload("User").Where("post_id = ?", postID).Find(&participants).Error; err != nil {
		return nil, fmt.Errorf("list participants by post: %w", err)
	}
	return participants, nil
}

// ListPostIDsByUser 获取用户参加的帖子 ID 列表。
func (r *ParticipantRepository) ListPostIDsByUser(userID uint) ([]uint, error) {
	var ids []uint
	if err := r.db.Model(&model.PostParticipant{}).Where("user_id = ? AND status = ?", userID, model.ParticipantAccepted).Pluck("post_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("list post ids by user: %w", err)
	}
	return ids, nil
}

// Update 更新参与者记录。
func (r *ParticipantRepository) Update(p *model.PostParticipant) error {
	if err := r.db.Save(p).Error; err != nil {
		return fmt.Errorf("update participant: %w", err)
	}
	return nil
}
