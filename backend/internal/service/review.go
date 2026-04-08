package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// ReviewService 评价业务逻辑。
type ReviewService struct {
	reviewRepo      *repository.ReviewRepository
	levelRepo       *repository.UserLevelRepository
	participantRepo *repository.ParticipantRepository
}

// NewReviewService 创建 ReviewService。
func NewReviewService(reviewRepo *repository.ReviewRepository, levelRepo *repository.UserLevelRepository, participantRepo *repository.ParticipantRepository) *ReviewService {
	return &ReviewService{reviewRepo: reviewRepo, levelRepo: levelRepo, participantRepo: participantRepo}
}

// CreateReviewRequest 创建评价请求。
type CreateReviewRequest struct {
	PostID        uint   `json:"post_id" binding:"required"`
	RevieweeID    uint   `json:"reviewee_id" binding:"required"`
	Punctuality   int    `json:"punctuality" binding:"required,min=1,max=5"`
	Personality   int    `json:"personality" binding:"required,min=1,max=5"`
	Compatibility int    `json:"compatibility" binding:"required,min=1,max=5"`
	Comment       string `json:"comment" binding:"max=500"`
}

// CreateReview 创建评价。
func (s *ReviewService) CreateReview(reviewerID uint, req CreateReviewRequest) (*model.Review, error) {
	if reviewerID == req.RevieweeID {
		return nil, errors.New("cannot review yourself")
	}

	// 校验评价者是否参加了该帖子
	if _, err := s.participantRepo.GetByPostAndUser(req.PostID, reviewerID); err != nil {
		return nil, errors.New("you are not a participant of this post")
	}

	// 校验被评价者是否参加了该帖子
	if _, err := s.participantRepo.GetByPostAndUser(req.PostID, req.RevieweeID); err != nil {
		return nil, errors.New("reviewee is not a participant of this post")
	}

	if _, err := s.reviewRepo.GetByPostAndReviewer(req.PostID, reviewerID, req.RevieweeID); err == nil {
		return nil, errors.New("already reviewed this user for this post")
	}

	review := &model.Review{
		PostID:        req.PostID,
		ReviewerID:    reviewerID,
		RevieweeID:    req.RevieweeID,
		Punctuality:   req.Punctuality,
		Personality:   req.Personality,
		Compatibility: req.Compatibility,
		Comment:       req.Comment,
		CreatedAt:     time.Now(),
	}

	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}

	// 更新被评价者的等级和平均分
	if err := s.updateUserLevel(req.RevieweeID); err != nil {
		return nil, fmt.Errorf("update level: %w", err)
	}

	// 评价者加经验
	if err := s.addExperience(reviewerID, 10); err != nil {
		return nil, fmt.Errorf("add reviewer exp: %w", err)
	}

	return review, nil
}

// GetReviewsByUser 获取用户收到的评价。
func (s *ReviewService) GetReviewsByUser(userID uint) ([]model.Review, error) {
	return s.reviewRepo.ListByReviewee(userID)
}

// GetReviewsByPost 获取帖子的评价。
func (s *ReviewService) GetReviewsByPost(postID uint) ([]model.Review, error) {
	return s.reviewRepo.ListByPost(postID)
}

func (s *ReviewService) updateUserLevel(userID uint) error {
	reviews, err := s.reviewRepo.ListByReviewee(userID)
	if err != nil {
		return err
	}

	level, err := s.levelRepo.GetOrCreate(userID)
	if err != nil {
		return err
	}

	if len(reviews) == 0 {
		return nil
	}

	var sumP, sumPer, sumC float64
	for _, r := range reviews {
		sumP += float64(r.Punctuality)
		sumPer += float64(r.Personality)
		sumC += float64(r.Compatibility)
	}

	n := float64(len(reviews))
	level.TotalReviews = len(reviews)
	level.AvgPunctuality = sumP / n
	level.AvgPersonality = sumPer / n
	level.AvgCompatibility = sumC / n

	return s.levelRepo.Update(level)
}

func (s *ReviewService) addExperience(userID uint, exp int) error {
	level, err := s.levelRepo.GetOrCreate(userID)
	if err != nil {
		return err
	}

	level.Experience += exp
	for level.Experience >= model.ExpForNextLevel(level.Level) && level.Level < 10 {
		level.Experience -= model.ExpForNextLevel(level.Level)
		level.Level++
	}

	return s.levelRepo.Update(level)
}

// CheckInService 打卡业务逻辑。
type CheckInService struct {
	checkInRepo *repository.CheckInRepository
	levelRepo   *repository.UserLevelRepository
}

// NewCheckInService 创建 CheckInService。
func NewCheckInService(checkInRepo *repository.CheckInRepository, levelRepo *repository.UserLevelRepository) *CheckInService {
	return &CheckInService{checkInRepo: checkInRepo, levelRepo: levelRepo}
}

// CreateCheckInRequest 创建打卡请求。
type CreateCheckInRequest struct {
	PostID         uint    `json:"post_id"`
	RestaurantName string  `json:"restaurant_name" binding:"required,max=100"`
	CuisineType    string  `json:"cuisine_type"`
	LocationName   string  `json:"location_name"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	PhotoURL       string  `json:"photo_url"`
	Note           string  `json:"note" binding:"max=500"`
	Rating         int     `json:"rating" binding:"min=1,max=5"`
}

// CreateCheckIn 创建打卡。
func (s *CheckInService) CreateCheckIn(userID uint, req CreateCheckInRequest) (*model.CheckIn, error) {
	checkIn := &model.CheckIn{
		UserID:         userID,
		PostID:         req.PostID,
		RestaurantName: req.RestaurantName,
		CuisineType:    req.CuisineType,
		LocationName:   req.LocationName,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		PhotoURL:       req.PhotoURL,
		Note:           req.Note,
		Rating:         req.Rating,
		CreatedAt:      time.Now(),
	}

	if err := s.checkInRepo.Create(checkIn); err != nil {
		return nil, err
	}

	// 打卡加经验
	level, err := s.levelRepo.GetOrCreate(userID)
	if err != nil {
		return checkIn, nil
	}
	level.TotalCheckIns++
	level.Experience += 20
	for level.Experience >= model.ExpForNextLevel(level.Level) && level.Level < 10 {
		level.Experience -= model.ExpForNextLevel(level.Level)
		level.Level++
	}
	s.levelRepo.Update(level)

	return checkIn, nil
}

// GetCheckIns 获取用户打卡列表。
func (s *CheckInService) GetCheckIns(userID uint) ([]model.CheckIn, error) {
	return s.checkInRepo.ListByUser(userID)
}

// LevelService 等级业务逻辑。
type LevelService struct {
	levelRepo *repository.UserLevelRepository
}

// NewLevelService 创建 LevelService。
func NewLevelService(levelRepo *repository.UserLevelRepository) *LevelService {
	return &LevelService{levelRepo: levelRepo}
}

// GetUserLevel 获取用户等级信息。
func (s *LevelService) GetUserLevel(userID uint) (*model.UserLevel, string, error) {
	level, err := s.levelRepo.GetOrCreate(userID)
	if err != nil {
		return nil, "", err
	}
	return level, level.LevelName(), nil
}
