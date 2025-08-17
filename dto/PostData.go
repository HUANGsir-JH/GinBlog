package dto

type PostData struct {
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content" binding:"required"`
	Visibility string `json:"visibility" binding:"required,oneof=public private"` // 公开或私密
}
