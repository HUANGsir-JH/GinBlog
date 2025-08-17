package utils

import (
	"GinBlog/db"
	"context"
	"time"
)

var ctx = context.Background()

// SetKeyWithExpires 设置键值对并设置过期时间,过期时间为time.Duration类型
func SetKeyWithExpires(key string, value interface{}, expiration time.Duration) error {
	// 设置键值对并设置过期时间
	err := db.RedisClient.Set(ctx, key, value, expiration).Err()
	if err != nil {
		return err // 返回错误
	}
	return nil // 返回nil表示成功
}

func SetKeyWithoutExpires(key string, value interface{}) error {
	// 设置键值对且不设置过期时间
	err := db.RedisClient.Set(ctx, key, value, 0).Err()
	if err != nil {
		return err // 返回错误
	}
	return nil // 返回nil表示成功
}

func GetValueByKey(key string) (string, error) {
	// 获取键对应的值
	value, err := db.RedisClient.Get(ctx, key).Result()
	if err != nil {
		if err.Error() == "redis: nil" {
			return "", nil // 如果键不存在，返回空字符串
		}
		return "", err // 返回其他错误
	}
	return value, nil // 返回获取到的值
}

func IsKeyExists(key string) (bool, error) {
	// 检查键是否存在
	exists, err := db.RedisClient.Exists(ctx, key).Result()
	if err != nil {
		return false, err // 返回错误
	}
	return exists > 0, nil // 如果存在，返回true，否则返回false
}
