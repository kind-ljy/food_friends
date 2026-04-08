package service

import (
	"math"

	"github.com/food-friends/backend/internal/model"
	"github.com/food-friends/backend/internal/repository"
)

// RestaurantService 餐厅业务逻辑。
type RestaurantService struct {
	restRepo *repository.RestaurantRepository
}

// NewRestaurantService 创建 RestaurantService。
func NewRestaurantService(restRepo *repository.RestaurantRepository) *RestaurantService {
	return &RestaurantService{restRepo: restRepo}
}

// CreateRestaurantRequest 创建餐厅请求。
type CreateRestaurantRequest struct {
	Name        string  `json:"name" binding:"required,max=100"`
	CuisineType string  `json:"cuisine_type" binding:"required"`
	Address     string  `json:"address" binding:"max=200"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Phone       string  `json:"phone"`
	AvgPrice    int     `json:"avg_price"`
	PhotoURL    string  `json:"photo_url"`
}

// CreateRestaurant 创建餐厅。
func (s *RestaurantService) CreateRestaurant(req CreateRestaurantRequest) (*model.Restaurant, error) {
	rest := &model.Restaurant{
		Name:        req.Name,
		CuisineType: req.CuisineType,
		Address:     req.Address,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Phone:       req.Phone,
		AvgPrice:    req.AvgPrice,
		PhotoURL:    req.PhotoURL,
	}
	if err := s.restRepo.Create(rest); err != nil {
		return nil, err
	}
	return rest, nil
}

// NearbyRestaurantResult 附近餐厅结果。
type NearbyRestaurantResult struct {
	Restaurant model.Restaurant `json:"restaurant"`
	DistanceKM float64          `json:"distance_km"`
}

// GetNearby 获取附近餐厅。
func (s *RestaurantService) GetNearby(lat, lng, radiusKM float64, cuisineType string, page, pageSize int) ([]NearbyRestaurantResult, error) {
	restaurants, err := s.restRepo.ListNearby(repository.NearbyParams{
		Latitude:    lat,
		Longitude:   lng,
		RadiusKM:    radiusKM,
		CuisineType: cuisineType,
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		return nil, err
	}

	var results []NearbyRestaurantResult
	for _, r := range restaurants {
		dist := haversineDistance(lat, lng, r.Latitude, r.Longitude)
		results = append(results, NearbyRestaurantResult{
			Restaurant: r,
			DistanceKM: math.Round(dist*100) / 100,
		})
	}

	return results, nil
}

// GetRestaurant 获取餐厅详情。
func (s *RestaurantService) GetRestaurant(id uint) (*model.Restaurant, error) {
	return s.restRepo.GetByID(id)
}

// GetByCuisine 按菜系获取餐厅。
func (s *RestaurantService) GetByCuisine(cuisineType string, limit int) ([]model.Restaurant, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return s.restRepo.ListByCuisine(cuisineType, limit)
}

// haversineDistance 计算两点间球面距离（km）。
func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKM = 6371.0

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKM * c
}
