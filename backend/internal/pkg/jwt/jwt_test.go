package jwt

import (
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	gen := NewGenerator("test-secret", 72)

	t.Run("generate and parse success", func(t *testing.T) {
		token, err := gen.Generate(42)
		if err != nil {
			t.Fatalf("generate token: %v", err)
		}
		if token == "" {
			t.Fatal("expected non-empty token")
		}

		claims, err := gen.Parse(token)
		if err != nil {
			t.Fatalf("parse token: %v", err)
		}
		if claims.UserID != 42 {
			t.Errorf("expected user_id 42, got %d", claims.UserID)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := gen.Parse("invalid-token")
		if err == nil {
			t.Error("expected error for invalid token")
		}
	})

	t.Run("expired token", func(t *testing.T) {
		expiredGen := NewGenerator("test-secret", 0)
		token, _ := expiredGen.Generate(1)
		time.Sleep(time.Second)
		_, err := expiredGen.Parse(token)
		if err == nil {
			t.Error("expected error for expired token")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		token, _ := gen.Generate(1)
		wrongGen := NewGenerator("wrong-secret", 72)
		_, err := wrongGen.Parse(token)
		if err == nil {
			t.Error("expected error for wrong secret")
		}
	})
}
