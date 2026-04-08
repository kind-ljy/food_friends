package service

import (
	"testing"

	"github.com/food-friends/backend/internal/database"
	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

func TestMatchEngine(t *testing.T) {
	engine := NewMatchEngine()

	t.Run("identical preferences score near 1.0", func(t *testing.T) {
		pref := &model.FoodPreference{
			CuisineTypes:        model.StringArray{"川菜", "火锅"},
			SpicyLevel:          model.SpicyHot,
			DietaryRestrictions: model.StringArray{"无"},
			BudgetMin:           50,
			BudgetMax:           100,
		}
		score := engine.CalculateScore(pref, pref)
		if score < 0.9 {
			t.Errorf("expected score >= 0.9 for identical prefs, got %f", score)
		}
	})

	t.Run("completely different preferences low score", func(t *testing.T) {
		a := &model.FoodPreference{
			CuisineTypes:        model.StringArray{"川菜"},
			SpicyLevel:          model.SpicyExtreme,
			DietaryRestrictions: model.StringArray{"素食"},
			BudgetMin:           200,
			BudgetMax:           500,
		}
		b := &model.FoodPreference{
			CuisineTypes:        model.StringArray{"日料"},
			SpicyLevel:          model.SpicyNone,
			DietaryRestrictions: model.StringArray{"清真"},
			BudgetMin:           20,
			BudgetMax:           50,
		}
		score := engine.CalculateScore(a, b)
		if score > 0.3 {
			t.Errorf("expected score <= 0.3 for different prefs, got %f", score)
		}
	})

	t.Run("partial overlap medium score", func(t *testing.T) {
		a := &model.FoodPreference{
			CuisineTypes:        model.StringArray{"川菜", "火锅", "烧烤"},
			SpicyLevel:          model.SpicyMedium,
			DietaryRestrictions: model.StringArray{"无"},
			BudgetMin:           50,
			BudgetMax:           150,
		}
		b := &model.FoodPreference{
			CuisineTypes:        model.StringArray{"火锅", "日料"},
			SpicyLevel:          model.SpicyMild,
			DietaryRestrictions: model.StringArray{"无"},
			BudgetMin:           80,
			BudgetMax:           200,
		}
		score := engine.CalculateScore(a, b)
		if score < 0.3 || score > 0.8 {
			t.Errorf("expected score between 0.3-0.8 for partial overlap, got %f", score)
		}
	})

	t.Run("nil preferences return default", func(t *testing.T) {
		score := engine.CalculateScore(nil, nil)
		if score != defaultScore {
			t.Errorf("expected default score %f, got %f", defaultScore, score)
		}
	})
}

func TestPostServiceCreateAndJoin(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	participantRepo := repository.NewParticipantRepository(db)
	levelRepo := repository.NewUserLevelRepository(db)
	authService := NewAuthService(userRepo)
	postService := NewPostService(postRepo, participantRepo, levelRepo)

	author, err := authService.Register(RegisterRequest{Username: "author", Password: "password123"})
	if err != nil {
		t.Fatalf("register author: %v", err)
	}

	joiner, err := authService.Register(RegisterRequest{Username: "joiner", Password: "password123"})
	if err != nil {
		t.Fatalf("register joiner: %v", err)
	}

	t.Run("create post", func(t *testing.T) {
		post, err := postService.CreatePost(author.ID, CreatePostRequest{
			Title:       "一起吃火锅",
			Description: "周末来一顿火锅吧",
			CuisineType: "火锅",
			DiningTime:  "2099-12-31T18:00:00Z",
			MaxPeople:   4,
		})
		if err != nil {
			t.Fatalf("create post: %v", err)
		}
		if post.Title != "一起吃火锅" {
			t.Errorf("expected title 一起吃火锅, got %s", post.Title)
		}
		if post.CurrentPeople != 1 {
			t.Errorf("expected current_people 1, got %d", post.CurrentPeople)
		}
	})

	t.Run("join post", func(t *testing.T) {
		if err := postService.JoinPost(1, joiner.ID); err != nil {
			t.Fatalf("join post: %v", err)
		}
	})

	t.Run("duplicate join rejected", func(t *testing.T) {
		if err := postService.JoinPost(1, joiner.ID); err == nil {
			t.Error("expected error for duplicate join")
		}
	})

	t.Run("author cannot join own post", func(t *testing.T) {
		if err := postService.JoinPost(1, author.ID); err == nil {
			t.Error("expected error for author joining own post")
		}
	})

	t.Run("accept participant", func(t *testing.T) {
		if err := postService.HandleParticipant(1, joiner.ID, author.ID, true); err != nil {
			t.Fatalf("accept participant: %v", err)
		}

		post, _, err := postService.GetPost(1)
		if err != nil {
			t.Fatalf("get post: %v", err)
		}
		if post.CurrentPeople != 2 {
			t.Errorf("expected current_people 2, got %d", post.CurrentPeople)
		}
	})

	t.Run("non-author cannot handle participant", func(t *testing.T) {
		if err := postService.HandleParticipant(1, joiner.ID, joiner.ID, true); err == nil {
			t.Error("expected error for non-author handling participant")
		}
	})
}
