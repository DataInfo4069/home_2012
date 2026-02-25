package service

import (
	"context"
	"encoding/json"
	"fmt"
	"luggage-storage/internal/model"
	"luggage-storage/pkg/cache"
	"math"
	"time"
)

type LocationService struct {
	cache *cache.RedisCache
}

func NewLocationService() *LocationService {
	return &LocationService{
		cache: cache.GetRedisCache(),
	}
}

// GetCityByLocation 根据经纬度获取城市信息
func (s *LocationService) GetCityByLocation(ctx context.Context, lat, lng float64) (*model.City, error) {
	// 缓存键
	cacheKey := fmt.Sprintf("location:%.4f:%.4f", lat, lng)
	
	// 尝试从缓存获取
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var city model.City
		if err := json.Unmarshal([]byte(cached), &city); err == nil {
			return &city, nil
		}
	}
	
	// 实际项目中这里应该调用第三方定位服务（如高德、百度地图API）
	// 这里使用模拟数据
	city := s.mockGeocode(lat, lng)
	
	// 缓存结果（30分钟）
	if data, err := json.Marshal(city); err == nil {
		s.cache.Set(ctx, cacheKey, string(data), 30*time.Minute)
	}
	
	return city, nil
}

// GetCityByIP 根据IP获取城市信息
func (s *LocationService) GetCityByIP(ctx context.Context, ip string) (*model.City, error) {
	cacheKey := fmt.Sprintf("ip_location:%s", ip)
	
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var city model.City
		if err := json.Unmarshal([]byte(cached), &city); err == nil {
			return &city, nil
		}
	}
	
	// 实际项目中调用IP定位服务
	city := s.mockIPLocation(ip)
	
	if data, err := json.Marshal(city); err == nil {
		s.cache.Set(ctx, cacheKey, string(data), 1*time.Hour)
	}
	
	return city, nil
}

// CalculateDistance 计算两点间距离（米）
func (s *LocationService) CalculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000 // 地球半径（米）
	
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180
	
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	
	return earthRadius * c
}

// 模拟地理编码
func (s *LocationService) mockGeocode(lat, lng float64) *model.City {
	// 简单模拟：根据经纬度范围判断城市
	if lat >= 39.8 && lat <= 40.0 && lng >= 116.3 && lng <= 116.5 {
		return &model.City{
			CityCode:  "110100",
			CityName:  "北京市",
			Province:  "北京市",
			Latitude:  39.9042,
			Longitude: 116.4074,
			IsHot:     true,
		}
	}
	return &model.City{
		CityCode:  "310100",
		CityName:  "上海市",
		Province:  "上海市",
		Latitude:  31.2304,
		Longitude: 121.4737,
		IsHot:     true,
	}
}

// 模拟IP定位
func (s *LocationService) mockIPLocation(ip string) *model.City {
	return &model.City{
		CityCode:  "440100",
		CityName:  "广州市",
		Province:  "广东省",
		Latitude:  23.1291,
		Longitude: 113.2644,
		IsHot:     true,
	}
}
