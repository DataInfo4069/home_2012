package model

// LocationRequest 定位请求
type LocationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	IP        string  `json:"ip"`
}

// City 城市信息
type City struct {
	CityCode     string  `json:"city_code"`
	CityName     string  `json:"city_name"`
	Province     string  `json:"province"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	IsHot        bool    `json:"is_hot"`
}

// StoragePoint 寄存点信息
type StoragePoint struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Distance    float64 `json:"distance"` // 距离（米）
	Price       float64 `json:"price"`
	Rating      float64 `json:"rating"`
	Available   bool    `json:"available"`
}

// StorageGuide 寄存指南
type StorageGuide struct {
	Title       string   `json:"title"`
	Rules       []string `json:"rules"`
	Process     []string `json:"process"`
	Notice      []string `json:"notice"`
	FAQ         []FAQ    `json:"faq"`
}

// FAQ 常见问题
type FAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
