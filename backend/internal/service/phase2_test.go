package service

import (
	"testing"

	"github.com/food-friends/backend/internal/database"
	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

func TestChatService(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	convRepo := repository.NewConversationRepository(db)
	msgRepo := repository.NewMessageRepository(db)
	authService := NewAuthService(userRepo)
	chatService := NewChatService(convRepo, msgRepo)

	userA, _ := authService.Register(RegisterRequest{Username: "alice", Password: "password123"})
	userB, _ := authService.Register(RegisterRequest{Username: "bob", Password: "password123"})

	t.Run("create private chat", func(t *testing.T) {
		conv, err := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		if err != nil {
			t.Fatalf("create private chat: %v", err)
		}
		if conv.Type != model.ConversationPrivate {
			t.Errorf("expected private, got %s", conv.Type)
		}
	})

	t.Run("get existing private chat", func(t *testing.T) {
		conv1, _ := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		conv2, _ := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		if conv1.ID != conv2.ID {
			t.Error("expected same conversation for same pair")
		}
	})

	t.Run("send message", func(t *testing.T) {
		conv, _ := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		msg, err := chatService.SendMessage(conv.ID, userA.ID, "你好！一起吃饭吗？", model.MessageText)
		if err != nil {
			t.Fatalf("send message: %v", err)
		}
		if msg.Content != "你好！一起吃饭吗？" {
			t.Errorf("wrong content: %s", msg.Content)
		}
	})

	t.Run("non-member cannot send", func(t *testing.T) {
		userC, _ := authService.Register(RegisterRequest{Username: "charlie", Password: "password123"})
		conv, _ := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		_, err := chatService.SendMessage(conv.ID, userC.ID, "hello", model.MessageText)
		if err == nil {
			t.Error("expected error for non-member")
		}
	})

	t.Run("get messages", func(t *testing.T) {
		conv, _ := chatService.GetOrCreatePrivateChat(userA.ID, userB.ID)
		msgs, err := chatService.GetMessages(conv.ID, userA.ID, 1, 20)
		if err != nil {
			t.Fatalf("get messages: %v", err)
		}
		if len(msgs) == 0 {
			t.Error("expected at least one message")
		}
	})

	t.Run("create group chat", func(t *testing.T) {
		conv, err := chatService.CreateGroupChat(999, []uint{userA.ID, userB.ID})
		if err != nil {
			t.Fatalf("create group chat: %v", err)
		}
		if conv.Type != model.ConversationGroup {
			t.Errorf("expected group, got %s", conv.Type)
		}
	})
}

func TestReviewAndLevelService(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	checkInRepo := repository.NewCheckInRepository(db)
	levelRepo := repository.NewUserLevelRepository(db)
	postRepo := repository.NewPostRepository(db)
	participantRepo := repository.NewParticipantRepository(db)

	authService := NewAuthService(userRepo)
	postService := NewPostService(postRepo, participantRepo, levelRepo)
	reviewService := NewReviewService(reviewRepo, levelRepo, participantRepo)
	checkInService := NewCheckInService(checkInRepo, levelRepo)
	levelService := NewLevelService(levelRepo)

	author, _ := authService.Register(RegisterRequest{Username: "reviewer", Password: "password123"})
	target, _ := authService.Register(RegisterRequest{Username: "target", Password: "password123"})

	post, _ := postService.CreatePost(author.ID, CreatePostRequest{
		Title: "测试帖子", CuisineType: "火锅", DiningTime: "2099-12-31T18:00:00Z", MaxPeople: 4,
	})

	// target 加入帖子并被接受，这样才能互评
	postService.JoinPost(post.ID, target.ID)
	postService.HandleParticipant(post.ID, target.ID, author.ID, true)

	t.Run("create review", func(t *testing.T) {
		review, err := reviewService.CreateReview(author.ID, CreateReviewRequest{
			PostID: post.ID, RevieweeID: target.ID,
			Punctuality: 5, Personality: 4, Compatibility: 5, Comment: "很好的饭搭子",
		})
		if err != nil {
			t.Fatalf("create review: %v", err)
		}
		if review.Punctuality != 5 {
			t.Errorf("expected punctuality 5, got %d", review.Punctuality)
		}
	})

	t.Run("cannot review self", func(t *testing.T) {
		_, err := reviewService.CreateReview(author.ID, CreateReviewRequest{
			PostID: post.ID, RevieweeID: author.ID,
			Punctuality: 5, Personality: 5, Compatibility: 5,
		})
		if err == nil {
			t.Error("expected error for self review")
		}
	})

	t.Run("cannot duplicate review", func(t *testing.T) {
		_, err := reviewService.CreateReview(author.ID, CreateReviewRequest{
			PostID: post.ID, RevieweeID: target.ID,
			Punctuality: 3, Personality: 3, Compatibility: 3,
		})
		if err == nil {
			t.Error("expected error for duplicate review")
		}
	})

	t.Run("get reviews by user", func(t *testing.T) {
		reviews, err := reviewService.GetReviewsByUser(target.ID)
		if err != nil {
			t.Fatalf("get reviews: %v", err)
		}
		if len(reviews) != 1 {
			t.Errorf("expected 1 review, got %d", len(reviews))
		}
	})

	t.Run("create checkin", func(t *testing.T) {
		checkIn, err := checkInService.CreateCheckIn(author.ID, CreateCheckInRequest{
			RestaurantName: "海底捞", CuisineType: "火锅", Rating: 5, Note: "好吃！",
		})
		if err != nil {
			t.Fatalf("create checkin: %v", err)
		}
		if checkIn.RestaurantName != "海底捞" {
			t.Errorf("wrong restaurant: %s", checkIn.RestaurantName)
		}
	})

	t.Run("get checkins", func(t *testing.T) {
		checkIns, err := checkInService.GetCheckIns(author.ID)
		if err != nil {
			t.Fatalf("get checkins: %v", err)
		}
		if len(checkIns) != 1 {
			t.Errorf("expected 1 checkin, got %d", len(checkIns))
		}
	})

	t.Run("level increases with experience", func(t *testing.T) {
		level, name, err := levelService.GetUserLevel(author.ID)
		if err != nil {
			t.Fatalf("get level: %v", err)
		}
		if level.Experience < 10 {
			t.Errorf("expected experience >= 10, got %d", level.Experience)
		}
		if name == "" {
			t.Error("expected non-empty level name")
		}
	})

	t.Run("target user level updated after review", func(t *testing.T) {
		level, _, err := levelService.GetUserLevel(target.ID)
		if err != nil {
			t.Fatalf("get level: %v", err)
		}
		if level.AvgPunctuality != 5.0 {
			t.Errorf("expected avg punctuality 5.0, got %f", level.AvgPunctuality)
		}
		if level.TotalReviews != 1 {
			t.Errorf("expected 1 review, got %d", level.TotalReviews)
		}
	})
}
