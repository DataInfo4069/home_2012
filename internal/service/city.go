package service

import (
	"context"
	"luggage-storage/internal/model"
	"strings"
)

type CityService struct{}

func NewCityService() *CityService {
	return &CityService{}
}

// GetAllCities 获取所有城市列表
func (s *CityService) GetAllCities(ctx context.Context) ([]*model.City, error) {
	// 实际项目中从数据库读取
	return s.mockCityList(), nil
}

// SearchCities 搜索城市
func (s *CityService) SearchCities(ctx context.Context, keyword string) ([]*model.City, error) {
	allCities := s.mockCityList()
	var result []*model.City
	
	keyword = strings.ToLower(keyword)
	for _, city := range allCities {
		if strings.Contains(strings.ToLower(city.CityName), keyword) ||
			strings.Contains(strings.ToLower(city.Province), keyword) {
			result = append(result, city)
		}
	}
	
	return result, nil
}

// mockCityList 模拟城市列表
func (s *CityService) mockCityList() []*model.City {
	return []*model.City{
		{CityCode: "110100", CityName: "北京市", Province: "北京市", Latitude: 39.9042, Longitude: 116.4074, IsHot: true},
		{CityCode: "310100", CityName: "上海市", Province: "上海市", Latitude: 31.2304, Longitude: 121.4737, IsHot: true},
		{CityCode: "440100", CityName: "广州市", Province: "广东省", Latitude: 23.1291, Longitude: 113.2644, IsHot: true},
		{CityCode: "440300", CityName: "深圳市", Province: "广东省", Latitude: 22.5431, Longitude: 114.0579, IsHot: true},
		{CityCode: "330100", CityName: "杭州市", Province: "浙江省", Latitude: 30.2741, Longitude: 120.1551, IsHot: true},
		{CityCode: "320100", CityName: "南京市", Province: "江苏省", Latitude: 32.0603, Longitude: 118.7969, IsHot: false},
		{CityCode: "510100", CityName: "成都市", Province: "四川省", Latitude: 30.5728, Longitude: 104.0668, IsHot: true},
	}
}
