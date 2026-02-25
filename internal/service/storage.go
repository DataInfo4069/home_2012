package service

import (
	"context"
	"luggage-storage/internal/model"
	"sort"
)

type StorageService struct {
	locationService *LocationService
}

func NewStorageService() *StorageService {
	return &StorageService{
		locationService: NewLocationService(),
	}
}

// SearchNearby 搜索附近寄存点
func (s *StorageService) SearchNearby(ctx context.Context, lat, lng float64, radius int, keyword string) ([]*model.StoragePoint, error) {
	// 实际项目中从数据库查询
	allPoints := s.mockStoragePoints()
	var result []*model.StoragePoint
	
	for _, point := range allPoints {
		distance := s.locationService.CalculateDistance(lat, lng, point.Latitude, point.Longitude)
		
		// 过滤半径范围
		if radius > 0 && distance > float64(radius) {
			continue
		}
		
		// 关键字过滤
		if keyword != "" && !contains(point.Name, keyword) && !contains(point.Address, keyword) {
			continue
		}
		
		point.Distance = distance
		result = append(result, point)
	}
	
	// 按距离排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Distance < result[j].Distance
	})
	
	return result, nil
}

// mockStoragePoints 模拟寄存点数据
func (s *StorageService) mockStoragePoints() []*model.StoragePoint {
	return []*model.StoragePoint{
		{
			ID: "SP001", Name: "北京站寄存点", Address: "北京市东城区北京站街1号",
			Latitude: 39.9042, Longitude: 116.4278, Price: 10.0, Rating: 4.8, Available: true,
		},
		{
			ID: "SP002", Name: "王府井寄存中心", Address: "北京市东城区王府井大街138号",
			Latitude: 39.9088, Longitude: 116.4134, Price: 15.0, Rating: 4.6, Available: true,
		},
		{
			ID: "SP003", Name: "天安门寄存服务", Address: "北京市东城区天安门广场",
			Latitude: 39.9054, Longitude: 116.3976, Price: 12.0, Rating: 4.9, Available: false,
		},
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > 0 && len(substr) > 0 && indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
