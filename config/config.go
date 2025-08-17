package config

import (
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port int
}

type JwtConfig struct {
	SecretKey string
	Lifespan  int // Token的有效期，单位为分
}

type DatabaseConfig struct {
	User     string
	Password string
	DbName   string
}

type Config struct {
	Server   ServerConfig
	Jwt      JwtConfig
	Database DatabaseConfig
}

var Conf Config

func InitConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("D:\\GoLand_Project\\GinBlog\\config") // 配置文件所在目录

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	// 解析配置文件
	if err := viper.Unmarshal(&Conf); err != nil {
		return err
	}

	// 监控配置文件变化
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		var newConf Config
		if err := viper.Unmarshal(&newConf); err != nil {
			return // 如果解析失败，则不更新配置
		}
		Conf = newConf // 更新全局配置
	})
	return nil
}
