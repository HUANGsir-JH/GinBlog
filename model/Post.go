package model

import (
	"gorm.io/gorm"
	"time"
)

type Post struct {
	Id         int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserId     int64          `json:"user_id" gorm:"not null"` // 外键，关联用户表
	Title      string         `json:"title" gorm:"not null"`
	Content    string         `json:"content" gorm:"type:text"`
	Visibility string         `json:"visibility" gorm:"default:'public'"`
	CreatedAt  time.Time      `json:"created_at" gorm:"autoCreateTime;not null"`
	UpdatedAt  time.Time      `json:"updated_at" gorm:"autoUpdateTime;not null"`
	DeletedAt  gorm.DeletedAt `json:"delete_at" gorm:"index"` // 软删除字段
}

func (Post) TableName() string {
	return "posts"
}
