package middleware

import (
	"GinBlog/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func JwtMiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "Authorization header is required"})
			c.Abort() // 表示中止请求处理
			return
		}
		// 验证 Bearer token 格式
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		token := strings.TrimSpace(authHeader[7:]) // 提取 Bearer 后面的 token
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is required"})
			c.Abort()
			return
		}
		// 添加对JWT的验证逻辑
		claims, err := utils.ParseToken(token)
		if err != nil {
			if err.Error() == "invalid token claims" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			}
			c.Abort() // 表示中止请求处理
			return
		}
		// 检查redis黑名单
		if isBlacklisted, err := utils.IsKeyExists(claims.RegisteredClaims.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check token blacklist"})
			c.Abort() // 表示中止请求处理
			return
		} else if isBlacklisted {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is blacklisted"})
			c.Abort() // 表示中止请求处理
			return
		}
		// 将解析后的用户信息存储到上下文中
		c.Set("userID", claims.ID)
		c.Set("username", claims.Username)
		c.Set("registeredClaims", claims.RegisteredClaims)

		c.Next() // 继续处理请求
	}
}
