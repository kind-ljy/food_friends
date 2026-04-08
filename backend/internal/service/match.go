// Package service 提供匹配引擎实现。
package service

import (
	"math"

	"github.com/food-friends/backend/internal/model"
)

const (
	weightCuisine  = 0.4
	weightSpicy    = 0.2
	weightBudget   = 0.2
	weightDietary  = 0.2
	defaultScore   = 0.5
	maxSpicyLevel  = 4.0
)

// MatchEngine 匹配引擎。
type MatchEngine struct{}

// NewMatchEngine 创建 MatchEngine。
func NewMatchEngine() *MatchEngine {
	return &MatchEngine{}
}

// CalculateScore 计算两个用户之间的匹配分数（0.0 ~ 1.0）。
func (e *MatchEngine) CalculateScore(a, b *model.FoodPreference) float64 {
	if a == nil || b == nil {
		return defaultScore
	}

	cuisineScore := e.cuisineOverlap(a.CuisineTypes, b.CuisineTypes)
	spicyScore := e.spicySimilarity(a.SpicyLevel, b.SpicyLevel)
	budgetScore := e.budgetOverlap(a.BudgetMin, a.BudgetMax, b.BudgetMin, b.BudgetMax)
	dietaryScore := e.dietaryCompatibility(a.DietaryRestrictions, b.DietaryRestrictions)

	score := weightCuisine*cuisineScore +
		weightSpicy*spicyScore +
		weightBudget*budgetScore +
		weightDietary*dietaryScore

	return math.Round(score*100) / 100
}

// CalculatePostScore 计算用户偏好与帖子菜系的匹配分数。
func (e *MatchEngine) CalculatePostScore(pref *model.FoodPreference, cuisineType string) float64 {
	if pref == nil {
		return defaultScore
	}

	for _, c := range pref.CuisineTypes {
		if c == cuisineType {
			return 1.0
		}
	}
	return 0.3
}

func (e *MatchEngine) cuisineOverlap(a, b model.StringArray) float64 {
	if len(a) == 0 || len(b) == 0 {
		return defaultScore
	}

	setB := make(map[string]bool)
	for _, v := range b {
		setB[v] = true
	}

	var intersection int
	for _, v := range a {
		if setB[v] {
			intersection++
		}
	}

	union := len(a) + len(b) - intersection
	if union == 0 {
		return 0
	}

	return float64(intersection) / float64(union)
}

func (e *MatchEngine) spicySimilarity(a, b model.SpicyLevel) float64 {
	diff := math.Abs(float64(a) - float64(b))
	return 1.0 - diff/maxSpicyLevel
}

func (e *MatchEngine) budgetOverlap(aMin, aMax, bMin, bMax int) float64 {
	if aMax == 0 || bMax == 0 {
		return defaultScore
	}

	overlapMin := max(aMin, bMin)
	overlapMax := min(aMax, bMax)

	if overlapMin > overlapMax {
		return 0
	}

	overlapRange := float64(overlapMax - overlapMin)
	totalRange := float64(max(aMax, bMax) - min(aMin, bMin))

	if totalRange == 0 {
		return 1.0
	}

	return overlapRange / totalRange
}

func (e *MatchEngine) dietaryCompatibility(a, b model.StringArray) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 1.0
	}

	hasRestrictionA := hasNonEmptyRestriction(a)
	hasRestrictionB := hasNonEmptyRestriction(b)

	if !hasRestrictionA && !hasRestrictionB {
		return 1.0
	}

	setA := make(map[string]bool)
	for _, v := range a {
		setA[v] = true
	}

	for _, v := range b {
		if setA[v] {
			return 1.0
		}
	}

	return 0.0
}

func hasNonEmptyRestriction(arr model.StringArray) bool {
	for _, v := range arr {
		if v != "" && v != "无" {
			return true
		}
	}
	return false
}
