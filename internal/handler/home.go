package handler

import (
	"luggage-storage/internal/model"
	"luggage-storage/internal/service"
	"net/http"
	"strconv"
	
	"github.com/gin-gonic/gin"
)

type HomeHandler struct {
	locationService *service.LocationService
	cityService     *service.CityService
	storageService  *service.StorageService
	guideService    *service.GuideService
}

func NewHomeHandler(
	locationService *service.LocationService,
	cityService *service.CityService,
	storageService *service.StorageService,
	guideService *service.GuideService,
) *HomeHandler {
	return &HomeHandler{
		locationService: locationService,
		cityService:     cityService,
		storageService:  storageService,
		guideService:    guideService,
	}
}

// GetCurrentLocation 获取当前定位城市
func (h *HomeHandler) GetCurrentLocation(c *gin.Context) {
	var req model.LocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	
	var city *model.City
	var err error
	
	// 优先使用 GPS 定位
	if req.Latitude != 0 && req.Longitude != 0 {
		city, err = h.locationService.GetCityByLocation(c.Request.Context(), req.Latitude, req.Longitude)
	} else if req.IP != "" {
		// 回退到 IP 定位
		city, err = h.locationService.GetCityByIP(c.Request.Context(), req.IP)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少定位信息"})
		return
	}
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "定位失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": city,
	})
}

// GetCityList 获取城市列表
func (h *HomeHandler) GetCityList(c *gin.Context) {
	cities, err := h.cityService.GetAllCities(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取城市列表失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": cities,
	})
}

// SearchCity 搜索城市
func (h *HomeHandler) SearchCity(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入搜索关键字"})
		return
	}
	
	cities, err := h.cityService.SearchCities(c.Request.Context(), keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": cities,
	})
}

// SearchStoragePoints 搜索寄存点
func (h *HomeHandler) SearchStoragePoints(c *gin.Context) {
	var req struct {
		Latitude  float64 `json:"latitude" binding:"required"`
		Longitude float64 `json:"longitude" binding:"required"`
		Radius    int     `json:"radius"`    // 搜索半径（米），0 表示不限制
		Keyword   string  `json:"keyword"`   // 关键字
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	
	points, err := h.storageService.SearchNearby(
		c.Request.Context(),
		req.Latitude,
		req.Longitude,
		req.Radius,
		req.Keyword,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": points,
	})
}

// GetStorageGuide 获取寄存指南
func (h *HomeHandler) GetStorageGuide(c *gin.Context) {
	guide, err := h.guideService.GetStorageGuide(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取指南失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": guide,
	})
}
