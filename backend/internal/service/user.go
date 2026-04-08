package service

import (
	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// UserService 用户业务逻辑。
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService 创建 UserService。
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// UpdateProfileRequest 更新个人资料请求。
type UpdateProfileRequest struct {
	Nickname string   `json:"nickname" binding:"max=32"`
	Avatar   string   `json:"avatar" binding:"max=256"`
	Gender   string   `json:"gender"`
	AgeGroup string   `json:"age_group"`
	Tags     []string `json:"tags"`
	Bio      string   `json:"bio" binding:"max=256"`
}

// GetByID 获取用户信息。
func (s *UserService) GetByID(id uint) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

// UpdateProfile 更新个人资料。
func (s *UserService) UpdateProfile(userID uint, req UpdateProfileRequest) (*model.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender != "" {
		user.Gender = req.Gender
	}
	if req.AgeGroup != "" {
		user.AgeGroup = req.AgeGroup
	}
	if req.Tags != nil {
		user.Tags = model.StringArray(req.Tags)
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}
