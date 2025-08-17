package controller

import (
	"GinBlog/dto"
	"GinBlog/model"
	"GinBlog/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// GetPostById "/post/:id" 获取指定ID的文章
func GetPostById(c *gin.Context) {
	id := c.Param("id")
	postId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}
	post, err := service.GetPostById(postId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve post"})
		return
	}
	if post == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"post": post})
}

// GetAllPosts "/allPosts" 获取所有公开文章
func GetAllPosts(c *gin.Context) {
	posts, err := service.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve posts"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

// GetPostsByUserId "/user/:id/posts" 获取指定用户的所有文章
func GetPostsByUserId(c *gin.Context) {
	id := c.Param("id")
	userId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	posts, err := service.GetPostsByUserId(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve posts"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

// GetPostsByPage "/postPage" 分页获取文章
func GetPostsByPage(c *gin.Context) {
	var query dto.PaginatorQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	if query.CurrentPage <= 0 {
		query.CurrentPage = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}
	response, err := service.GetPostsByPage(&query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve posts"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// CreatePost "/post" 创建新文章
func CreatePost(c *gin.Context) {
	var postData dto.PostData
	if err := c.ShouldBindJSON(&postData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	post := &model.Post{
		Title:      postData.Title,
		Content:    postData.Content,
		Visibility: postData.Visibility,
	}
	userId, _ := c.Get("userID") // 假设用户ID存储在上下文中
	post.UserId = userId.(int64)
	if err := service.CreatePost(post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Post created successfully"})
}

// UpdatePost "/post" 更新文章
func UpdatePost(c *gin.Context) {
	var post model.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if post.Id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}
	userId, _ := c.Get("userID") // 假设用户ID存储在上下文中
	post.UserId = userId.(int64)
	if err := service.UpdatePost(&post); err != nil {
		if err.Error() == "unauthorized to update this post" {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to update this post"})
			return
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post updated successfully"})
}

// DeletePost "/post/:id" 删除文章
func DeletePost(c *gin.Context) {
	id := c.Param("id")
	postId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}
	userId, _ := c.Get("userID") // 假设用户ID存储在上下文中
	userIdint64 := userId.(int64)
	if err := service.DeletePost(postId, userIdint64); err != nil {
		if err.Error() == "unauthorized to delete this post" {
			c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to delete this post"})
			return
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}
