package utils

import (
	"GinBlog/config"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"time"
)

type UserClaims struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func GenerateToken(id int64, username string) (string, error) {
	secretKey := []byte(config.Conf.Jwt.SecretKey) // 从配置文件中获取密钥
	lifespan := config.Conf.Jwt.Lifespan           // 从配置文件中获取Token
	now := time.Now()
	var user = UserClaims{
		ID:       id,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "GinBlog",                                                          // 这是一个发行者，通常是应用名称
			ID:        uuid.New().String(),                                                // 这是一个唯一标识符，通常是一个UUID或其他唯一值
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(lifespan) * time.Minute)), // 这是一个过期时间，由配置文件中的Lifespan决定
			IssuedAt:  jwt.NewNumericDate(now),                                            // 这是一个签发时间，通常是当前时间
			NotBefore: jwt.NewNumericDate(now),                                            // 这是一个生效时间，通常是当前时间
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, user)
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", errors.New("failed to sign token")
	}
	return tokenString, nil
}

func ParseToken(tokenString string) (*UserClaims, error) {
	secretKey := []byte(config.Conf.Jwt.SecretKey) // 从配置文件中获取密钥
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, errors.New("invalid token claims")
	}
}

func IsTokenValid(tokenString string) bool {
	_, err := ParseToken(tokenString)
	return err == nil
}
