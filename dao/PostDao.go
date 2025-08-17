package dao

import (
	"GinBlog/db"
	"GinBlog/dto"
	"GinBlog/model"
	"errors"
)

func GetPostById(postId int64) (*model.Post, error) {
	var post model.Post
	result := db.DB.First(&post, postId)
	if result.Error != nil {
		return nil, result.Error
	}
	return &post, nil
}

func GetAllPosts() ([]model.Post, error) {
	var posts []model.Post
	result := db.DB.Where("visibility = ?", "public").Find(&posts)
	if result.Error != nil {
		return nil, result.Error
	}
	return posts, nil
}

func GetPostsByUserId(userId int64) ([]model.Post, error) {
	var posts []model.Post
	result := db.DB.Where("user_id = ?", userId).Find(&posts)
	if result.Error != nil {
		return nil, result.Error
	}
	return posts, nil
}

// GetPostsByPage 分页查询
func GetPostsByPage(query *dto.PaginatorQuery) (dto.PaginatorResponse, error) {
	var posts []model.Post
	var totalCount int64

	dbQuery := db.DB.Model(&model.Post{}).Where("visibility = ?", "public")

	if query.Title != "" {
		dbQuery = dbQuery.Where("title LIKE ?", "%"+query.Title+"%")
	}

	// 计算总记录数
	if err := dbQuery.Count(&totalCount).Error; err != nil {
		return dto.PaginatorResponse{}, err
	}

	// 计算总页数
	totalPages := (totalCount + query.PageSize - 1) / query.PageSize

	// 获取当前页的数据
	offset := (query.CurrentPage - 1) * query.PageSize
	if err := dbQuery.Offset(int(offset)).Limit(int(query.PageSize)).Find(&posts).Error; err != nil {
		return dto.PaginatorResponse{}, err
	}

	response := dto.PaginatorResponse{
		TotalCount:  totalCount,
		TotalPages:  totalPages,
		CurrentPage: query.CurrentPage,
		PageSize:    query.PageSize,
		Posts:       posts,
	}
	return response, nil
}

func CreatePost(post *model.Post) error {
	result := db.DB.Create(post)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func UpdatePost(post *model.Post) error {
	oldPost, err := GetPostById(post.Id)
	if err != nil {
		return err
	}
	if oldPost.UserId != post.UserId {
		return errors.New("unauthorized to update this post")
	}
	query := db.DB.Model(&post).Where("id = ?", post.Id)
	if oldPost.Title != "" && oldPost.Title != post.Title {
		query.Update("title", post.Title)
	}
	if oldPost.Content != "" && oldPost.Content != post.Content {
		query.Update("content", post.Content)
	}
	if oldPost.Visibility != post.Visibility {
		query.Update("visibility", post.Visibility)
	}

	if query.Error != nil {
		return query.Error
	}
	return nil
}

func DeletePost(postId int64, userId int64) error {
	post, err := GetPostById(postId)
	if err != nil {
		return err
	}
	if post.UserId != userId {
		return errors.New("unauthorized to delete this post")
	}
	result := db.DB.Delete(&model.Post{}, postId)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("post not found")
	}
	return nil
}
