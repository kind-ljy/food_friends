package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// StringArray 字符串数组类型，用于 GORM 存储 JSON 数组。
type StringArray []string

// Scan 从数据库读取。
func (a *StringArray) Scan(value any) error {
	if value == nil {
		*a = nil
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, a)
}

// Value 写入数据库。
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}
	b, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// SpicyLevel 辣度等级。
type SpicyLevel int

const (
	SpicyNone    SpicyLevel = 0 // 不吃辣
	SpicyMild    SpicyLevel = 1 // 微辣
	SpicyMedium  SpicyLevel = 2 // 中辣
	SpicyHot     SpicyLevel = 3 // 重辣
	SpicyExtreme SpicyLevel = 4 // 变态辣
)

// FoodPreference 用户口味偏好。
type FoodPreference struct {
	ID                  uint        `gorm:"primaryKey" json:"id"`
	UserID              uint        `gorm:"uniqueIndex;not null" json:"user_id"`
	CuisineTypes        StringArray `gorm:"type:text" json:"cuisine_types"`
	SpicyLevel          SpicyLevel  `json:"spicy_level"`
	DietaryRestrictions StringArray `gorm:"type:text" json:"dietary_restrictions"`
	BudgetMin           int         `json:"budget_min"`
	BudgetMax           int         `json:"budget_max"`
}

// ValidCuisineTypes 支持的菜系列表。
var ValidCuisineTypes = map[string]bool{
	"川菜": true, "粤菜": true, "湘菜": true, "鲁菜": true,
	"苏菜": true, "浙菜": true, "闽菜": true, "徽菜": true,
	"日料": true, "韩料": true, "西餐": true, "东南亚": true,
	"火锅": true, "烧烤": true, "小吃": true, "素食": true,
	"海鲜": true, "自助": true, "咖啡简餐": true, "其他": true,
}

// ValidDietaryRestrictions 支持的饮食限制列表。
var ValidDietaryRestrictions = map[string]bool{
	"无":   true,
	"素食":  true,
	"清真":  true,
	"无麸质": true,
	"低碳水": true,
	"无乳制品": true,
	"坚果过敏": true,
}
