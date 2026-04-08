// Package service 提供业务逻辑层实现。
package service

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// AuthService 认证业务逻辑。
type AuthService struct {
	userRepo *repository.UserRepository
}

// NewAuthService 创建 AuthService。
func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

// RegisterRequest 注册请求。
type RegisterRequest struct {
	Username string   `json:"username" binding:"required,min=3,max=32"`
	Password string   `json:"password" binding:"required,min=6,max=64"`
	Nickname string   `json:"nickname" binding:"max=32"`
	Avatar   string   `json:"avatar"`
	Gender   string   `json:"gender"`
	AgeGroup string   `json:"age_group"`
	Tags     []string `json:"tags"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册。
func (s *AuthService) Register(req RegisterRequest) (*model.User, error) {
	if _, err := s.userRepo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("username already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Nickname:     nickname,
		Avatar:       req.Avatar,
		Gender:       req.Gender,
		AgeGroup:     req.AgeGroup,
		Tags:         model.StringArray(req.Tags),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录，返回用户信息。
func (s *AuthService) Login(req LoginRequest) (*model.User, error) {
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid username or password")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	return user, nil
}
