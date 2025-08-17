package model

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	Id        int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	Username  string         `json:"username" gorm:"unique;not null"`
	Password  string         `json:"password" gorm:"not null"`
	Email     string         `json:"email" gorm:"unique;not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime;not null"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime;not null"`
	DeletedAt gorm.DeletedAt `json:"delete_at" gorm:"index"` // 软删除字段
}

func (User) TableName() string {
	return "users"
}
