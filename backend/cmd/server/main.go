// Package main food_friends 后端服务入口。
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/food-friends/backend/internal/config"
	"github.com/food-friends/backend/internal/database"
	"github.com/food-friends/backend/internal/handler"
	"github.com/food-friends/backend/internal/pkg/jwt"
	"github.com/food-friends/backend/internal/repository"
	"github.com/food-friends/backend/internal/router"
	"github.com/food-friends/backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}

	// repositories
	userRepo := repository.NewUserRepository(db)
	prefRepo := repository.NewPreferenceRepository(db)
	postRepo := repository.NewPostRepository(db)
	participantRepo := repository.NewParticipantRepository(db)
	convRepo := repository.NewConversationRepository(db)
	msgRepo := repository.NewMessageRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	checkInRepo := repository.NewCheckInRepository(db)
	levelRepo := repository.NewUserLevelRepository(db)
	restRepo := repository.NewRestaurantRepository(db)
	recRepo := repository.NewRecommendationRepository(db)
	feedRepo := repository.NewFeedRepository(db)
	buddyRepo := repository.NewBuddyRepository(db)

	// services
	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	prefService := service.NewPreferenceService(prefRepo)
	postService := service.NewPostService(postRepo, participantRepo, levelRepo)
	chatService := service.NewChatService(convRepo, msgRepo)
	reviewService := service.NewReviewService(reviewRepo, levelRepo, participantRepo)
	checkInService := service.NewCheckInService(checkInRepo, levelRepo)
	levelService := service.NewLevelService(levelRepo)
	recommendService := service.NewRecommendService(userRepo, prefRepo, reviewRepo, levelRepo, recRepo)
	restaurantService := service.NewRestaurantService(restRepo)
	feedService := service.NewFeedService(feedRepo, buddyRepo)
	buddyService := service.NewBuddyService(buddyRepo)

	// jwt
	jwtGen := jwt.NewGenerator(cfg.JWT.Secret, cfg.JWT.ExpireHour)

	// handlers
	authHandler := handler.NewAuthHandler(authService, jwtGen)
	userHandler := handler.NewUserHandler(userService, prefService)
	postHandler := handler.NewPostHandler(postService, reviewRepo)
	chatHandler := handler.NewChatHandler(chatService)
	reviewHandler := handler.NewReviewHandler(reviewService, checkInService, levelService)
	recommendHandler := handler.NewRecommendHandler(recommendService, restaurantService)
	feedHandler := handler.NewFeedHandler(feedService, buddyService)

	// 启动帖子过期检查定时器（每分钟检查一次）
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if n, err := postService.ExpireOldPosts(); err == nil && n > 0 {
				log.Printf("expired %d old posts", n)
			}
		}
	}()

	r := router.Setup(router.Deps{
		AuthHandler:      authHandler,
		UserHandler:      userHandler,
		PostHandler:      postHandler,
		ChatHandler:      chatHandler,
		ReviewHandler:    reviewHandler,
		RecommendHandler: recommendHandler,
		FeedHandler:      feedHandler,
		JWTGen:           jwtGen,
		Mode:             cfg.Server.Mode,
	})

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Food Friends server starting on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
