package db

import (
	"GinBlog/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDatabase() error {
	user := config.Conf.Database.User
	password := config.Conf.Database.Password
	dbName := config.Conf.Database.DbName
	if user == "" || password == "" || dbName == "" {
		return nil // 如果没有配置数据库信息，则不进行任何操作
	}
	dsn := user + ":" + password + "@tcp(127.0.0.1:3306)/" + dbName + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}
	DB = db
	return nil
}
