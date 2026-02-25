package cache

import (
	"context"
	"time"
	
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client
var redisAvailable bool

type RedisCache struct {
	client *redis.Client
}

// InitRedis 初始化 Redis 连接
func InitRedis(addr, password string, db int) {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	
	// 测试连接
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		redisAvailable = false
	} else {
		redisAvailable = true
	}
}

// GetRedisCache 获取 Redis 缓存实例
func GetRedisCache() *RedisCache {
	return &RedisCache{client: redisClient}
}

// Set 设置缓存
func (r *RedisCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	if !redisAvailable || r.client == nil {
		return nil // 优雅降级
	}
	return r.client.Set(ctx, key, value, expiration).Err()
}

// Get 获取缓存
func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	if !redisAvailable || r.client == nil {
		return "", redis.Nil // 优雅降级
	}
	return r.client.Get(ctx, key).Result()
}

// Delete 删除缓存
func (r *RedisCache) Delete(ctx context.Context, key string) error {
	if !redisAvailable || r.client == nil {
		return nil // 优雅降级
	}
	return r.client.Del(ctx, key).Err()
}
