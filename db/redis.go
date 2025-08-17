package db

import (
	"context"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis() error {
	var Ctx = context.Background()
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis 地址
		Password: "",               // 密码（默认为空）
		DB:       1,                // 使用默认数据库
	})
	// 测试连接
	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		return err // 如果连接失败，返回错误
	}
	return nil // 返回nil表示初始化成功
}
