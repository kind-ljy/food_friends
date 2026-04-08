package service

import (
	"math"
	"testing"

	"github.com/food-friends/backend/internal/database"
	"github.com/food-friends/backend/internal/repository"
)

func TestRecommendService(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	prefRepo := repository.NewPreferenceRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	levelRepo := repository.NewUserLevelRepository(db)
	recRepo := repository.NewRecommendationRepository(db)
	authService := NewAuthService(userRepo)
	prefService := NewPreferenceService(prefRepo)
	recommendService := NewRecommendService(userRepo, prefRepo, reviewRepo, levelRepo, recRepo)

	userA, _ := authService.Register(RegisterRequest{Username: "foodie_a", Password: "password123"})
	userB, _ := authService.Register(RegisterRequest{Username: "foodie_b", Password: "password123"})
	userC, _ := authService.Register(RegisterRequest{Username: "foodie_c", Password: "password123"})

	prefService.UpdatePreference(userA.ID, UpdatePreferenceRequest{
		CuisineTypes: []string{"川菜", "火锅", "烧烤"}, SpicyLevel: 3,
		DietaryRestrictions: []string{"无"}, BudgetMin: 50, BudgetMax: 150,
	})
	prefService.UpdatePreference(userB.ID, UpdatePreferenceRequest{
		CuisineTypes: []string{"川菜", "火锅"}, SpicyLevel: 3,
		DietaryRestrictions: []string{"无"}, BudgetMin: 60, BudgetMax: 120,
	})
	prefService.UpdatePreference(userC.ID, UpdatePreferenceRequest{
		CuisineTypes: []string{"日料", "西餐"}, SpicyLevel: 0,
		DietaryRestrictions: []string{"素食"}, BudgetMin: 200, BudgetMax: 500,
	})

	t.Run("get recommendations returns similar users first", func(t *testing.T) {
		recs, err := recommendService.GetDailyRecommendations(userA.ID, 10)
		if err != nil {
			t.Fatalf("get recommendations: %v", err)
		}
		if len(recs) < 2 {
			t.Fatalf("expected at least 2 recommendations, got %d", len(recs))
		}
		// userB 应该排在 userC 前面（口味更匹配）
		var scoreB, scoreC float64
		for _, r := range recs {
			if r.User.ID == userB.ID {
				scoreB = r.Score
			}
			if r.User.ID == userC.ID {
				scoreC = r.Score
			}
		}
		if scoreB <= scoreC {
			t.Errorf("expected userB score(%f) > userC score(%f)", scoreB, scoreC)
		}
	})

	t.Run("recommendation has reason", func(t *testing.T) {
		recs, _ := recommendService.GetDailyRecommendations(userA.ID, 10)
		for _, r := range recs {
			if r.Reason == "" {
				t.Errorf("expected non-empty reason for user %d", r.User.ID)
			}
		}
	})

	t.Run("handle recommendation", func(t *testing.T) {
		err := recommendService.HandleRecommendation(1, "liked")
		if err != nil {
			t.Fatalf("handle recommendation: %v", err)
		}
	})
}

func TestRestaurantService(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	restRepo := repository.NewRestaurantRepository(db)
	restService := NewRestaurantService(restRepo)

	t.Run("create restaurant", func(t *testing.T) {
		rest, err := restService.CreateRestaurant(CreateRestaurantRequest{
			Name: "海底捞(深圳南山店)", CuisineType: "火锅", Address: "深圳市南山区",
			Latitude: 22.5431, Longitude: 113.9526, AvgPrice: 120,
		})
		if err != nil {
			t.Fatalf("create restaurant: %v", err)
		}
		if rest.Name != "海底捞(深圳南山店)" {
			t.Errorf("wrong name: %s", rest.Name)
		}
	})

	t.Run("create more restaurants", func(t *testing.T) {
		restService.CreateRestaurant(CreateRestaurantRequest{
			Name: "外婆家(南山店)", CuisineType: "浙菜", Address: "深圳市南山区",
			Latitude: 22.5440, Longitude: 113.9530, AvgPrice: 80,
		})
		restService.CreateRestaurant(CreateRestaurantRequest{
			Name: "一风堂(福田店)", CuisineType: "日料", Address: "深圳市福田区",
			Latitude: 22.5200, Longitude: 114.0500, AvgPrice: 60,
		})
	})

	t.Run("get nearby restaurants", func(t *testing.T) {
		results, err := restService.GetNearby(22.5435, 113.9528, 5, "", 1, 20)
		if err != nil {
			t.Fatalf("get nearby: %v", err)
		}
		if len(results) < 2 {
			t.Errorf("expected at least 2 nearby restaurants, got %d", len(results))
		}
		for _, r := range results {
			if r.DistanceKM > 5 {
				t.Errorf("restaurant %s too far: %.2f km", r.Restaurant.Name, r.DistanceKM)
			}
		}
	})

	t.Run("filter by cuisine", func(t *testing.T) {
		results, err := restService.GetByCuisine("火锅", 10)
		if err != nil {
			t.Fatalf("get by cuisine: %v", err)
		}
		if len(results) != 1 {
			t.Errorf("expected 1 hotpot restaurant, got %d", len(results))
		}
	})

	t.Run("haversine distance sanity check", func(t *testing.T) {
		// 深圳南山到福田约 10-15km
		dist := haversineDistance(22.5431, 113.9526, 22.5200, 114.0500)
		if dist < 5 || dist > 20 {
			t.Errorf("expected distance 5-20 km, got %.2f", dist)
		}
	})
}

func TestHaversineDistance(t *testing.T) {
	// 已知：北京(39.9042, 116.4074) 到上海(31.2304, 121.4737) 约 1068 km
	dist := haversineDistance(39.9042, 116.4074, 31.2304, 121.4737)
	if math.Abs(dist-1068) > 50 {
		t.Errorf("expected ~1068 km, got %.0f km", dist)
	}

	// 同一点距离为 0
	if d := haversineDistance(22.5, 113.9, 22.5, 113.9); d != 0 {
		t.Errorf("expected 0 for same point, got %f", d)
	}
}
