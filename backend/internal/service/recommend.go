package service

import (
	"math"
	"sort"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// RecommendService 推荐业务逻辑。
type RecommendService struct {
	userRepo    *repository.UserRepository
	prefRepo    *repository.PreferenceRepository
	reviewRepo  *repository.ReviewRepository
	levelRepo   *repository.UserLevelRepository
	recRepo     *repository.RecommendationRepository
	matchEngine *MatchEngine
}

// NewRecommendService 创建 RecommendService。
func NewRecommendService(
	userRepo *repository.UserRepository,
	prefRepo *repository.PreferenceRepository,
	reviewRepo *repository.ReviewRepository,
	levelRepo *repository.UserLevelRepository,
	recRepo *repository.RecommendationRepository,
) *RecommendService {
	return &RecommendService{
		userRepo:    userRepo,
		prefRepo:    prefRepo,
		reviewRepo:  reviewRepo,
		levelRepo:   levelRepo,
		recRepo:     recRepo,
		matchEngine: NewMatchEngine(),
	}
}

// UserRecommendation 用户推荐结果。
type UserRecommendation struct {
	RecID      uint                 `json:"rec_id"`
	User       model.UserPublic     `json:"user"`
	Score      float64              `json:"score"`
	Reason     string               `json:"reason"`
	Level      *model.UserLevel     `json:"level,omitempty"`
	Preference *model.FoodPreference `json:"preference,omitempty"`
}

// GetDailyRecommendations 获取今日推荐饭搭子。
func (s *RecommendService) GetDailyRecommendations(userID uint, limit int) ([]UserRecommendation, error) {
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	myPref, _ := s.prefRepo.GetByUserID(userID)

	// 获取已有推荐记录
	existing, _ := s.recRepo.ListByUser(userID, 50)
	if len(existing) >= limit {
		return s.convertExistingRecs(existing[:limit]), nil
	}

	// 生成新推荐：遍历所有用户计算匹配度
	candidates, err := s.findCandidates(userID, myPref, limit*3)
	if err != nil {
		return nil, err
	}

	// 排序并取 top N
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	// 保存推荐记录并回写 ID
	for i := range candidates {
		if !s.recRepo.HasRecommendation(userID, candidates[i].User.ID) {
			rec := &model.MatchRecommendation{
				UserID:         userID,
				RecommendedUID: candidates[i].User.ID,
				Score:          candidates[i].Score,
				Reason:         candidates[i].Reason,
				Status:         "pending",
			}
			s.recRepo.Create(rec)
			candidates[i].RecID = rec.ID
		}
	}

	return candidates, nil
}

// HandleRecommendation 处理推荐（喜欢/跳过）。
func (s *RecommendService) HandleRecommendation(recID uint, status string) error {
	return s.recRepo.UpdateStatus(recID, status)
}

func (s *RecommendService) findCandidates(userID uint, myPref *model.FoodPreference, maxScan int) ([]UserRecommendation, error) {
	var candidates []UserRecommendation

	// 简单遍历用户（生产环境应分页+索引优化）
	for uid := uint(1); uid <= uint(maxScan); uid++ {
		if uid == userID {
			continue
		}

		user, err := s.userRepo.GetByID(uid)
		if err != nil {
			continue
		}

		if s.recRepo.HasRecommendation(userID, uid) {
			continue
		}

		theirPref, _ := s.prefRepo.GetByUserID(uid)

		// 基础口味匹配
		prefScore := s.matchEngine.CalculateScore(myPref, theirPref)

		// 信誉加成
		level, _ := s.levelRepo.GetOrCreate(uid)
		reputationBonus := 0.0
		if level != nil && level.TotalReviews > 0 {
			avgRating := (level.AvgPunctuality + level.AvgPersonality + level.AvgCompatibility) / 3.0
			reputationBonus = (avgRating / 5.0) * 0.15
		}

		// 活跃度加成
		activityBonus := 0.0
		if level != nil {
			activityBonus = math.Min(float64(level.Level)/10.0, 1.0) * 0.1
		}

		finalScore := prefScore*0.7 + reputationBonus + activityBonus
		finalScore = math.Round(finalScore*100) / 100

		reason := buildReason(myPref, theirPref, level)

		candidates = append(candidates, UserRecommendation{
			User:       user.ToPublic(),
			Score:      finalScore,
			Reason:     reason,
			Level:      level,
			Preference: theirPref,
		})
	}

	return candidates, nil
}

func (s *RecommendService) convertExistingRecs(recs []model.MatchRecommendation) []UserRecommendation {
	var result []UserRecommendation
	for _, r := range recs {
		result = append(result, UserRecommendation{
			RecID:  r.ID,
			User:   r.RecommendedUser.ToPublic(),
			Score:  r.Score,
			Reason: r.Reason,
		})
	}
	return result
}

func buildReason(myPref, theirPref *model.FoodPreference, level *model.UserLevel) string {
	if myPref == nil || theirPref == nil {
		return "新用户推荐"
	}

	// 找共同菜系
	common := findCommonCuisines(myPref.CuisineTypes, theirPref.CuisineTypes)
	reason := ""
	if len(common) > 0 {
		reason = "都喜欢" + common[0]
		if len(common) > 1 {
			reason += "、" + common[1]
		}
	}

	if myPref.SpicyLevel == theirPref.SpicyLevel {
		if reason != "" {
			reason += "，"
		}
		reason += "辣度一致"
	}

	if level != nil && level.Level >= 3 {
		if reason != "" {
			reason += "，"
		}
		reason += level.LevelName()
	}

	if reason == "" {
		reason = "口味相近"
	}

	return reason
}

func findCommonCuisines(a, b model.StringArray) []string {
	setB := make(map[string]bool)
	for _, v := range b {
		setB[v] = true
	}
	var common []string
	for _, v := range a {
		if setB[v] {
			common = append(common, v)
		}
	}
	return common
}
