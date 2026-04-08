package service

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// PostService 帖子业务逻辑。
type PostService struct {
	postRepo        *repository.PostRepository
	participantRepo *repository.ParticipantRepository
	levelRepo       *repository.UserLevelRepository
}

// NewPostService 创建 PostService。
func NewPostService(postRepo *repository.PostRepository, participantRepo *repository.ParticipantRepository, levelRepo *repository.UserLevelRepository) *PostService {
	return &PostService{
		postRepo:        postRepo,
		participantRepo: participantRepo,
		levelRepo:       levelRepo,
	}
}

// CreatePostRequest 创建帖子请求。
type CreatePostRequest struct {
	Title        string  `json:"title" binding:"required,max=100"`
	Description  string  `json:"description" binding:"max=500"`
	CuisineType  string  `json:"cuisine_type" binding:"required"`
	LocationName string  `json:"location_name" binding:"max=100"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	DiningTime   string  `json:"dining_time" binding:"required"`
	MaxPeople    int     `json:"max_people" binding:"required,min=2,max=20"`
}

// UpdatePostRequest 更新帖子请求。
type UpdatePostRequest struct {
	Title        string `json:"title" binding:"max=100"`
	Description  string `json:"description" binding:"max=500"`
	LocationName string `json:"location_name" binding:"max=100"`
	Status       string `json:"status"`
}

// CreatePost 创建约饭帖。
func (s *PostService) CreatePost(authorID uint, req CreatePostRequest) (*model.Post, error) {
	if !model.ValidCuisineTypes[req.CuisineType] {
		return nil, fmt.Errorf("invalid cuisine type: %s", req.CuisineType)
	}

	diningTime, err := time.Parse(time.RFC3339, req.DiningTime)
	if err != nil {
		return nil, errors.New("invalid dining_time format, use RFC3339")
	}

	if diningTime.Before(time.Now()) {
		return nil, errors.New("dining_time cannot be in the past")
	}

	post := &model.Post{
		AuthorID:      authorID,
		Title:         req.Title,
		Description:   req.Description,
		CuisineType:   req.CuisineType,
		LocationName:  req.LocationName,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		DiningTime:    diningTime,
		MaxPeople:     req.MaxPeople,
		CurrentPeople: 1,
		Status:        model.PostStatusOpen,
	}

	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}

	participant := &model.PostParticipant{
		PostID:   post.ID,
		UserID:   authorID,
		Status:   model.ParticipantAccepted,
		JoinedAt: time.Now(),
	}
	if err := s.participantRepo.Create(participant); err != nil {
		return nil, fmt.Errorf("create author participant: %w", err)
	}

	return post, nil
}

// GetPost 获取帖子详情。
func (s *PostService) GetPost(id uint) (*model.Post, []model.PostParticipant, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return nil, nil, err
	}

	participants, err := s.participantRepo.ListByPost(id)
	if err != nil {
		return nil, nil, err
	}

	return post, participants, nil
}

// ListPosts 帖子列表。
func (s *PostService) ListPosts(params repository.PostListParams) ([]model.Post, int64, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 50 {
		params.PageSize = 20
	}
	return s.postRepo.List(params)
}

// ListMyPosts 我发布的帖子。
func (s *PostService) ListMyPosts(userID uint) ([]model.Post, error) {
	return s.postRepo.ListByAuthor(userID)
}

// ListJoinedPosts 我参加的帖子。
func (s *PostService) ListJoinedPosts(userID uint) ([]model.Post, error) {
	ids, err := s.participantRepo.ListPostIDsByUser(userID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}

	var posts []model.Post
	for _, id := range ids {
		post, err := s.postRepo.GetByID(id)
		if err != nil {
			continue
		}
		posts = append(posts, *post)
	}
	return posts, nil
}

// UpdatePost 更新帖子（仅作者可操作）。
func (s *PostService) UpdatePost(postID, userID uint, req UpdatePostRequest) (*model.Post, error) {
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return nil, err
	}

	if post.AuthorID != userID {
		return nil, errors.New("forbidden: not the author")
	}

	if req.Title != "" {
		post.Title = req.Title
	}
	if req.Description != "" {
		post.Description = req.Description
	}
	if req.LocationName != "" {
		post.LocationName = req.LocationName
	}
	if req.Status != "" {
		oldStatus := post.Status
		post.Status = model.PostStatus(req.Status)

		// 帖子关闭时，给所有已接受的参与者 +1 约饭次数 + 30经验
		if post.Status == model.PostStatusClosed && oldStatus != model.PostStatusClosed {
			s.updateDiningsForParticipants(post.ID)
		}
	}

	if err := s.postRepo.Update(post); err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) updateDiningsForParticipants(postID uint) {
	parts, err := s.participantRepo.ListByPost(postID)
	if err != nil {
		return
	}
	for _, p := range parts {
		if p.Status != model.ParticipantAccepted {
			continue
		}
		level, err := s.levelRepo.GetOrCreate(p.UserID)
		if err != nil {
			continue
		}
		level.TotalDinings++
		level.Experience += 30
		for level.Experience >= model.ExpForNextLevel(level.Level) && level.Level < 10 {
			level.Experience -= model.ExpForNextLevel(level.Level)
			level.Level++
		}
		s.levelRepo.Update(level)
	}
}

// DeletePost 删除帖子（仅作者可操作）。
func (s *PostService) DeletePost(postID, userID uint) error {
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return err
	}

	if post.AuthorID != userID {
		return errors.New("forbidden: not the author")
	}

	return s.postRepo.Delete(postID)
}

// JoinPost 报名参加约饭。
func (s *PostService) JoinPost(postID, userID uint) error {
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return err
	}

	if post.Status != model.PostStatusOpen {
		return errors.New("post is not open for joining")
	}

	if post.AuthorID == userID {
		return errors.New("you are already the author of this post")
	}

	if _, err := s.participantRepo.GetByPostAndUser(postID, userID); err == nil {
		return errors.New("already joined this post")
	}

	participant := &model.PostParticipant{
		PostID:   postID,
		UserID:   userID,
		Status:   model.ParticipantPending,
		JoinedAt: time.Now(),
	}

	return s.participantRepo.Create(participant)
}

// HandleParticipant 处理报名请求（接受/拒绝），仅作者可操作。
func (s *PostService) HandleParticipant(postID, participantUserID, operatorID uint, accept bool) error {
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return err
	}

	if post.AuthorID != operatorID {
		return errors.New("forbidden: not the author")
	}

	p, err := s.participantRepo.GetByPostAndUser(postID, participantUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("participant not found")
		}
		return err
	}

	if accept {
		if post.CurrentPeople >= post.MaxPeople {
			return errors.New("post is already full")
		}
		p.Status = model.ParticipantAccepted
		post.CurrentPeople++
		if post.CurrentPeople >= post.MaxPeople {
			post.Status = model.PostStatusFull
		}
		if err := s.postRepo.Update(post); err != nil {
			return err
		}
	} else {
		p.Status = model.ParticipantRejected
	}

	return s.participantRepo.Update(p)
}

// ExpireOldPosts 自动将过期帖子标记为 expired 并更新参与者约饭次数。
func (s *PostService) ExpireOldPosts() (int, error) {
	ids, err := s.postRepo.ExpireOldPosts()
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		s.updateDiningsForParticipants(id)
	}
	return len(ids), nil
}

// PendingReviewPost 待评价的帖子信息。
type PendingReviewPost struct {
	Post         model.Post `json:"post"`
	Participants []uint     `json:"participant_ids"`
}

// ListPendingReviews 获取用户待评价的帖子（已结束/过期且参与了但还没评价完所有人）。
func (s *PostService) ListPendingReviews(userID uint, reviewRepo interface{ HasReviewed(postID, reviewerID, revieweeID uint) bool }) ([]PendingReviewPost, error) {
	// 获取用户参与的帖子 ID
	postIDs, err := s.participantRepo.ListPostIDsByUser(userID)
	if err != nil {
		return nil, err
	}

	posts, err := s.postRepo.ListByIDs(postIDs)
	if err != nil {
		return nil, err
	}

	var result []PendingReviewPost
	for _, post := range posts {
		if post.Status != model.PostStatusClosed && post.Status != model.PostStatusExpired {
			continue
		}
		// 检查是否有未评价的参与者
		parts, _ := s.participantRepo.ListByPost(post.ID)
		var unreviewedIDs []uint
		for _, p := range parts {
			if p.UserID == userID || p.Status != model.ParticipantAccepted {
				continue
			}
			if !reviewRepo.HasReviewed(post.ID, userID, p.UserID) {
				unreviewedIDs = append(unreviewedIDs, p.UserID)
			}
		}
		if len(unreviewedIDs) > 0 {
			result = append(result, PendingReviewPost{Post: post, Participants: unreviewedIDs})
		}
	}
	return result, nil
}

// CountPendingJoins 统计用户作为作者的帖子中待处理的报名数。
func (s *PostService) CountPendingJoins(userID uint) (int, error) {
	posts, err := s.postRepo.ListByAuthor(userID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, post := range posts {
		if post.Status != model.PostStatusOpen && post.Status != model.PostStatusFull {
			continue
		}
		parts, _ := s.participantRepo.ListByPost(post.ID)
		for _, p := range parts {
			if p.Status == model.ParticipantPending {
				count++
			}
		}
	}
	return count, nil
}
