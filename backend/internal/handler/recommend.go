package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/food-friends/backend/internal/middleware"
	"github.com/food-friends/backend/internal/pkg/response"
	"github.com/food-friends/backend/internal/service"
)

// RecommendHandler 推荐请求处理器。
type RecommendHandler struct {
	recommendService  *service.RecommendService
	restaurantService *service.RestaurantService
}

// NewRecommendHandler 创建 RecommendHandler。
func NewRecommendHandler(rs *service.RecommendService, rest *service.RestaurantService) *RecommendHandler {
	return &RecommendHandler{recommendService: rs, restaurantService: rest}
}

// GetDailyRecommendations 获取今日推荐饭搭子。
func (h *RecommendHandler) GetDailyRecommendations(c *gin.Context) {
	userID := middleware.GetUserID(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	recs, err := h.recommendService.GetDailyRecommendations(userID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, recs)
}

// HandleRecommendation 处理推荐（喜欢/跳过）。
func (h *RecommendHandler) HandleRecommendation(c *gin.Context) {
	recID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid recommendation id")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"` // liked / passed
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if req.Status != "liked" && req.Status != "passed" {
		response.BadRequest(c, "status must be 'liked' or 'passed'")
		return
	}

	if err := h.recommendService.HandleRecommendation(uint(recID), req.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetNearbyRestaurants 获取附近餐厅。
func (h *RecommendHandler) GetNearbyRestaurants(c *gin.Context) {
	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng"), 64)
	radius, _ := strconv.ParseFloat(c.DefaultQuery("radius", "5"), 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if lat == 0 || lng == 0 {
		response.BadRequest(c, "lat and lng are required")
		return
	}

	results, err := h.restaurantService.GetNearby(lat, lng, radius, c.Query("cuisine_type"), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, results)
}

// GetRestaurant 获取餐厅详情。
func (h *RecommendHandler) GetRestaurant(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid restaurant id")
		return
	}

	rest, err := h.restaurantService.GetRestaurant(uint(id))
	if err != nil {
		response.NotFound(c, "restaurant not found")
		return
	}

	response.Success(c, rest)
}

// CreateRestaurant 创建餐厅。
func (h *RecommendHandler) CreateRestaurant(c *gin.Context) {
	var req service.CreateRestaurantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	rest, err := h.restaurantService.CreateRestaurant(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "success", "data": rest})
}

// GetRestaurantsByCuisine 按菜系获取餐厅。
func (h *RecommendHandler) GetRestaurantsByCuisine(c *gin.Context) {
	cuisineType := c.Param("cuisine")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	restaurants, err := h.restaurantService.GetByCuisine(cuisineType, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, restaurants)
}
