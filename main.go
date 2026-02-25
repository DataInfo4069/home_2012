package main

import (
	"luggage-storage/internal/handler"
	"luggage-storage/internal/service"
	"luggage-storage/pkg/cache"
	"net/http"
	
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化缓存（如果 Redis 不可用，会优雅降级）
	cache.InitRedis("localhost:6379", "", 0)
	
	// 初始化服务
	locationService := service.NewLocationService()
	cityService := service.NewCityService()
	storageService := service.NewStorageService()
	guideService := service.NewGuideService()
	
	// 初始化处理器
	homeHandler := handler.NewHomeHandler(locationService, cityService, storageService, guideService)
	
	r := gin.Default()
	
	// CORS 中间件
	r.Use(corsMiddleware())
	
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	
	// 首页相关路由
	api := r.Group("/api/v1")
	{
		api.POST("/location/current", homeHandler.GetCurrentLocation)
		api.GET("/cities", homeHandler.GetCityList)
		api.GET("/cities/search", homeHandler.SearchCity)
		api.POST("/storage/search", homeHandler.SearchStoragePoints)
		api.GET("/guide", homeHandler.GetStorageGuide)
	}
	
	r.Run(":8080")
}

// CORS 中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
