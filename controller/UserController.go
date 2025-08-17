package controller

import "C"
import (
	"GinBlog/dto"
	"GinBlog/model"
	"GinBlog/service"
	"GinBlog/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strconv"
	"time"
)

// GetUserByID "/user/:id" 获取指定ID的用户
func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	userId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	user, err := service.GetUserById(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func Login(c *gin.Context) {
	var login dto.LoginData
	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}
	user, err := service.GetUserByUsername(login.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil || !utils.ComparePassword(user.Password, login.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	token, err := utils.GenerateToken(user.Id, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}

func Register(c *gin.Context) {
	var user dto.RegisterData
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}
	newUser := &model.User{
		Username: user.Username,
		Email:    user.Email,
		Password: user.Password,
	}
	err := service.CreateUser(newUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

func Logout(c *gin.Context) {
	registeredClaims, exists := c.Get("registeredClaims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	// 将jti添加到redis黑名单中
	jti := registeredClaims.(jwt.RegisteredClaims).ID
	expire := registeredClaims.(jwt.RegisteredClaims).ExpiresAt.Sub(time.Now())
	err := utils.SetKeyWithExpires(jti, "blocked-token", expire)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log out"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Logout successful"})
}

func UpdateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}
	userId, _ := c.Get("userID")
	user.Id = userId.(int64)
	if err := service.UpdateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}
	// 把旧的token加入黑名单
	registeredClaims, _ := c.Get("registeredClaims")
	jti := registeredClaims.(jwt.RegisteredClaims).ID
	expire := registeredClaims.(jwt.RegisteredClaims).ExpiresAt.Sub(time.Now())
	err := utils.SetKeyWithExpires(jti, "blocked-token", expire)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}
