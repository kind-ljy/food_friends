package service

import (
	"errors"
	"time"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// FeedService 动态业务逻辑。
type FeedService struct {
	feedRepo  *repository.FeedRepository
	buddyRepo *repository.BuddyRepository
}

// NewFeedService 创建 FeedService。
func NewFeedService(feedRepo *repository.FeedRepository, buddyRepo *repository.BuddyRepository) *FeedService {
	return &FeedService{feedRepo: feedRepo, buddyRepo: buddyRepo}
}

// CreateFeedRequest 发布动态请求。
type CreateFeedRequest struct {
	Content  string   `json:"content" binding:"required,max=1000"`
	Images   []string `json:"images"`
	PostID   uint     `json:"post_id"`
	Location string   `json:"location"`
}

// FeedWithMeta 带元数据的动态。
type FeedWithMeta struct {
	model.Feed
	Liked      bool  `json:"liked"`
	BuddyCount int64 `json:"buddy_count"`
}

// CreateFeed 发布动态。
func (s *FeedService) CreateFeed(userID uint, req CreateFeedRequest) (*model.Feed, error) {
	feed := &model.Feed{
		UserID:    userID,
		Content:   req.Content,
		Images:    model.StringArray(req.Images),
		PostID:    req.PostID,
		Location:  req.Location,
		CreatedAt: time.Now(),
	}
	if err := s.feedRepo.Create(feed); err != nil {
		return nil, err
	}
	return feed, nil
}

// ListFeeds 动态列表（带用户点赞状态）。
func (s *FeedService) ListFeeds(userID uint, page, pageSize int) ([]FeedWithMeta, error) {
	if page <= 0 { page = 1 }
	if pageSize <= 0 || pageSize > 50 { pageSize = 20 }

	feeds, err := s.feedRepo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var result []FeedWithMeta
	for _, f := range feeds {
		result = append(result, FeedWithMeta{
			Feed:       f,
			Liked:      s.feedRepo.HasLiked(f.ID, userID),
			BuddyCount: s.buddyRepo.CountBuddies(f.UserID),
		})
	}
	return result, nil
}

// ListUserFeeds 用户的动态。
func (s *FeedService) ListUserFeeds(userID, viewerID uint) ([]FeedWithMeta, error) {
	feeds, err := s.feedRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	var result []FeedWithMeta
	for _, f := range feeds {
		result = append(result, FeedWithMeta{Feed: f, Liked: s.feedRepo.HasLiked(f.ID, viewerID)})
	}
	return result, nil
}

// ToggleLike 点赞/取消点赞。
func (s *FeedService) ToggleLike(feedID, userID uint) (bool, error) {
	if s.feedRepo.HasLiked(feedID, userID) {
		s.feedRepo.Unlike(feedID, userID)
		s.feedRepo.DecrementLikes(feedID)
		return false, nil
	}
	s.feedRepo.Like(feedID, userID)
	s.feedRepo.IncrementLikes(feedID)
	return true, nil
}

// AddComment 添加评论。
func (s *FeedService) AddComment(feedID, userID uint, content string) (*model.FeedComment, error) {
	if content == "" {
		return nil, errors.New("comment cannot be empty")
	}
	comment := &model.FeedComment{FeedID: feedID, UserID: userID, Content: content, CreatedAt: time.Now()}
	if err := s.feedRepo.CreateComment(comment); err != nil {
		return nil, err
	}
	s.feedRepo.IncrementComments(feedID)
	return comment, nil
}

// GetComments 获取评论列表。
func (s *FeedService) GetComments(feedID uint) ([]model.FeedComment, error) {
	return s.feedRepo.ListComments(feedID)
}

// BuddyService 饭友业务逻辑。
type BuddyService struct {
	buddyRepo *repository.BuddyRepository
}

// NewBuddyService 创建 BuddyService。
func NewBuddyService(buddyRepo *repository.BuddyRepository) *BuddyService {
	return &BuddyService{buddyRepo: buddyRepo}
}

// ToggleBuddy 添加/移除饭友。
func (s *BuddyService) ToggleBuddy(userID, buddyID uint) (bool, error) {
	if userID == buddyID {
		return false, errors.New("cannot add yourself as buddy")
	}
	if s.buddyRepo.IsBuddy(userID, buddyID) {
		s.buddyRepo.RemoveBuddy(userID, buddyID)
		return false, nil
	}
	s.buddyRepo.AddBuddy(userID, buddyID)
	return true, nil
}

// IsBuddy 是否是饭友。
func (s *BuddyService) IsBuddy(userID, buddyID uint) bool {
	return s.buddyRepo.IsBuddy(userID, buddyID)
}

// ListBuddies 饭友列表。
func (s *BuddyService) ListBuddies(userID uint) ([]model.FoodBuddy, error) {
	return s.buddyRepo.ListBuddies(userID)
}

// CountBuddies 饭友数。
func (s *BuddyService) CountBuddies(userID uint) int64 {
	return s.buddyRepo.CountBuddies(userID)
}
