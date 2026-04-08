// Package database 提供数据库连接管理。
package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/food-friends/backend/internal/config"
	"github.com/food-friends/backend/internal/model"
)

// New 根据配置创建数据库连接。
// 当 DB_DRIVER=sqlite 时使用 SQLite 文件数据库（开发/演示），否则使用 PostgreSQL。
func New(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	if cfg.Driver == "sqlite" {
		db, err := gorm.Open(sqlite.Open(cfg.SQLitePath), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err != nil {
			return nil, fmt.Errorf("connect sqlite: %w", err)
		}
		return db, nil
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	return db, nil
}

// NewTestDB 创建用于测试的 SQLite 内存数据库。
func NewTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("create test database: %w", err)
	}

	if err := AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("auto migrate test database: %w", err)
	}

	return db, nil
}

// AutoMigrate 自动迁移所有模型。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.FoodPreference{},
		&model.Post{},
		&model.PostParticipant{},
		&model.Conversation{},
		&model.ConversationMember{},
		&model.Message{},
		&model.Review{},
		&model.CheckIn{},
		&model.UserLevel{},
		&model.Restaurant{},
		&model.MatchRecommendation{},
		&model.Feed{},
		&model.FeedLike{},
		&model.FeedComment{},
		&model.FoodBuddy{},
	)
}
