package main

import (
	"GinBlog/config"
	"GinBlog/controller"
	"GinBlog/db"
	"GinBlog/middleware"
	"github.com/gin-gonic/gin"
	"strconv"
)

func main() {
	// 初始化Viper配置
	if err := config.InitConfig(); err != nil {
		panic("Failed to initialize configuration: " + err.Error())
	}
	// 初始化MySQL数据库
	if err := db.InitDatabase(); err != nil {
		panic("Failed to initialize mysql: " + err.Error())
	}
	// 初始化Redis数据库
	if err := db.InitRedis(); err != nil {
		panic("Failed to initialize Redis: " + err.Error())
	}

	router := gin.Default()

	router.GET("/blog/login", controller.Login)        // 登录接口
	router.POST("/blog/register", controller.Register) // 注册接口

	// 设置路由
	protected := router.Group("/api/v1")
	protected.Use(middleware.JwtMiddleWare())
	{
		protected.GET("/post/:id", controller.GetPostById)            // 获取指定ID的文章
		protected.GET("/user/:id", controller.GetUserByID)            // 获取指定ID的用户
		protected.GET("/logout", controller.Logout)                   // 登出接口
		protected.PUT("/user", controller.UpdateUser)                 // 更新用户信息
		protected.GET("/allPosts", controller.GetAllPosts)            // 获取所有公开文章
		protected.GET("/user/:id/posts", controller.GetPostsByUserId) // 获取指定用户的所有文章
		protected.POST("/post", controller.CreatePost)                // 创建新文章
		protected.PUT("/post", controller.UpdatePost)                 // 更新文章
		protected.DELETE("/post/:id", controller.DeletePost)          // 删除文章
		protected.GET("/postPage", controller.GetPostsByPage)         // 分页获取文章
	}

	port := config.Conf.Server.Port
	// 启动服务器
	router.Run(":" + strconv.Itoa(port)) // 将端口转换为字符串并启动服务器
}
