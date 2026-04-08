package service

import (
	"testing"

	"github.com/food-friends/backend/internal/database"
	"github.com/food-friends/backend/internal/repository"
)

func TestRegisterAndLogin(t *testing.T) {
	db, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("create test db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	authService := NewAuthService(userRepo)

	t.Run("register success", func(t *testing.T) {
		user, err := authService.Register(RegisterRequest{
			Username: "testuser",
			Password: "password123",
			Nickname: "Test User",
		})
		if err != nil {
			t.Fatalf("register failed: %v", err)
		}
		if user.Username != "testuser" {
			t.Errorf("expected username testuser, got %s", user.Username)
		}
		if user.Nickname != "Test User" {
			t.Errorf("expected nickname Test User, got %s", user.Nickname)
		}
	})

	t.Run("register duplicate username", func(t *testing.T) {
		_, err := authService.Register(RegisterRequest{
			Username: "testuser",
			Password: "password456",
		})
		if err == nil {
			t.Error("expected error for duplicate username")
		}
	})

	t.Run("login success", func(t *testing.T) {
		user, err := authService.Login(LoginRequest{
			Username: "testuser",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("login failed: %v", err)
		}
		if user.Username != "testuser" {
			t.Errorf("expected username testuser, got %s", user.Username)
		}
	})

	t.Run("login wrong password", func(t *testing.T) {
		_, err := authService.Login(LoginRequest{
			Username: "testuser",
			Password: "wrongpassword",
		})
		if err == nil {
			t.Error("expected error for wrong password")
		}
	})

	t.Run("login nonexistent user", func(t *testing.T) {
		_, err := authService.Login(LoginRequest{
			Username: "nouser",
			Password: "password123",
		})
		if err == nil {
			t.Error("expected error for nonexistent user")
		}
	})
}
