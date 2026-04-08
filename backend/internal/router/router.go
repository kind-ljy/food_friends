// Package router 提供 HTTP 路由注册。
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/handler"
	mw "github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/pkg/jwt"
)

// Deps 路由依赖。
type Deps struct {
	AuthHandler      *handler.AuthHandler
	UserHandler      *handler.UserHandler
	PostHandler      *handler.PostHandler
	ChatHandler      *handler.ChatHandler
	ReviewHandler    *handler.ReviewHandler
	RecommendHandler *handler.RecommendHandler
	FeedHandler      *handler.FeedHandler
	JWTGen           *jwt.Generator
	Mode             string
}

// Setup 初始化并返回路由引擎。
func Setup(deps Deps) *gin.Engine {
	gin.SetMode(deps.Mode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), mw.CORS())

	r.GET("/health", handler.Health)

	v1 := r.Group("/api/v1")

	auth := v1.Group("/auth")
	{
		auth.POST("/register", deps.AuthHandler.Register)
		auth.POST("/login", deps.AuthHandler.Login)
	}

	protected := v1.Group("")
	protected.Use(mw.Auth(deps.JWTGen))
	{
		users := protected.Group("/users")
		{
			users.GET("/me", deps.UserHandler.GetMe)
			users.PUT("/me", deps.UserHandler.UpdateMe)
			users.GET("/me/preferences", deps.UserHandler.GetPreferences)
			users.PUT("/me/preferences", deps.UserHandler.UpdatePreferences)
			users.GET("/me/level", deps.ReviewHandler.GetMyLevel)
			users.GET("/me/checkins", deps.ReviewHandler.GetMyCheckIns)
			users.GET("/:id", deps.UserHandler.GetUser)
			users.GET("/:id/reviews", deps.ReviewHandler.GetReviewsByUser)
			users.GET("/:id/checkins", deps.ReviewHandler.GetUserCheckIns)
			users.GET("/:id/level", deps.ReviewHandler.GetUserLevel)
		}

		posts := protected.Group("/posts")
		{
			posts.POST("", deps.PostHandler.Create)
			posts.GET("", deps.PostHandler.List)
			posts.GET("/mine", deps.PostHandler.Mine)
			posts.GET("/joined", deps.PostHandler.Joined)
			posts.GET("/pending-reviews", deps.PostHandler.PendingReviews)
			posts.GET("/:id", deps.PostHandler.Get)
			posts.PUT("/:id", deps.PostHandler.Update)
			posts.DELETE("/:id", deps.PostHandler.Delete)
			posts.POST("/:id/join", deps.PostHandler.Join)
			posts.PUT("/:id/participants/:uid", deps.PostHandler.HandleParticipant)
			posts.GET("/:id/reviews", deps.ReviewHandler.GetReviewsByPost)
		}

		// 用户未读计数
		protected.GET("/badges", deps.PostHandler.Badges)

		chat := protected.Group("/conversations")
		{
			chat.GET("", deps.ChatHandler.GetConversations)
			chat.POST("/group", deps.ChatHandler.CreateGroupChat)
			chat.POST("/private", deps.ChatHandler.CreatePrivateChat)
			chat.GET("/:id/messages", deps.ChatHandler.GetMessages)
			chat.POST("/:id/messages", deps.ChatHandler.SendMessage)
		}

		protected.POST("/reviews", deps.ReviewHandler.CreateReview)
		protected.POST("/checkins", deps.ReviewHandler.CreateCheckIn)

		// 动态 Feed
		feeds := protected.Group("/feeds")
		{
			feeds.POST("", deps.FeedHandler.CreateFeed)
			feeds.GET("", deps.FeedHandler.ListFeeds)
			feeds.POST("/:id/like", deps.FeedHandler.ToggleLike)
			feeds.POST("/:id/comments", deps.FeedHandler.AddComment)
			feeds.GET("/:id/comments", deps.FeedHandler.GetComments)
		}

		// 饭友
		buddies := protected.Group("/buddies")
		{
			buddies.GET("", deps.FeedHandler.ListBuddies)
			buddies.POST("/:id", deps.FeedHandler.ToggleBuddy)
			buddies.GET("/:id/status", deps.FeedHandler.GetBuddyStatus)
		}

		// 用户动态
		users.GET("/:id/feeds", deps.FeedHandler.ListUserFeeds)

		// Phase 3: 推荐 + 餐厅
		recommend := protected.Group("/recommend")
		{
			recommend.GET("/daily", deps.RecommendHandler.GetDailyRecommendations)
			recommend.PUT("/:id", deps.RecommendHandler.HandleRecommendation)
		}

		restaurants := protected.Group("/restaurants")
		{
			restaurants.GET("/nearby", deps.RecommendHandler.GetNearbyRestaurants)
			restaurants.GET("/cuisine/:cuisine", deps.RecommendHandler.GetRestaurantsByCuisine)
			restaurants.GET("/:id", deps.RecommendHandler.GetRestaurant)
			restaurants.POST("", deps.RecommendHandler.CreateRestaurant)
		}
	}

	return r
}
