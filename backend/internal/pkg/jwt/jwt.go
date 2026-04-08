// Package jwt 提供 JWT token 的生成和解析。
package jwt

import (
	"errors"
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

// Claims JWT 自定义声明。
type Claims struct {
	UserID uint `json:"user_id"`
	gojwt.RegisteredClaims
}

// Generator JWT token 生成器。
type Generator struct {
	secret     []byte
	expireHour int
}

// NewGenerator 创建 token 生成器。
func NewGenerator(secret string, expireHour int) *Generator {
	return &Generator{
		secret:     []byte(secret),
		expireHour: expireHour,
	}
}

// Generate 生成 JWT token。
func (g *Generator) Generate(userID uint) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: gojwt.RegisteredClaims{
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Duration(g.expireHour) * time.Hour)),
			IssuedAt:  gojwt.NewNumericDate(time.Now()),
		},
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(g.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return tokenStr, nil
}

// Parse 解析并验证 JWT token。
func (g *Generator) Parse(tokenStr string) (*Claims, error) {
	token, err := gojwt.ParseWithClaims(tokenStr, &Claims{}, func(token *gojwt.Token) (any, error) {
		if _, ok := token.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return g.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
