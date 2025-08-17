package service

import (
	"GinBlog/dao"
	"GinBlog/dto"
	"GinBlog/model"
)

func GetPostById(postId int64) (*model.Post, error) {
	post, err := dao.GetPostById(postId)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func GetAllPosts() ([]model.Post, error) {
	posts, err := dao.GetAllPosts()
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func GetPostsByUserId(userId int64) ([]model.Post, error) {
	posts, err := dao.GetPostsByUserId(userId)
	if err != nil {
		return nil, err
	}
	return posts, nil
}

func CreatePost(post *model.Post) error {
	if post == nil {
		return nil
	}
	err := dao.CreatePost(post)
	if err != nil {
		return err
	}
	return nil
}

func UpdatePost(post *model.Post) error {
	if post == nil {
		return nil
	}
	err := dao.UpdatePost(post)
	if err != nil {
		return err
	}
	return nil
}

func DeletePost(postId int64, userId int64) error {
	if postId <= 0 {
		return nil
	}
	err := dao.DeletePost(postId, userId)
	if err != nil {
		return err
	}
	return nil
}

func GetPostsByPage(query *dto.PaginatorQuery) (dto.PaginatorResponse, error) {
	return dao.GetPostsByPage(query)
}
