package dao

import (
	"GinBlog/db"
	"GinBlog/model"
)

func GetUserById(userId int64) (*model.User, error) {
	var user model.User
	result := db.DB.First(&user, userId)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	result := db.DB.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	result := db.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func CheckUsernameExists(username string) (bool, error) {
	var count int64
	result := db.DB.Model(&model.User{}).Where("username = ?", username).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func CheckEmailExists(email string) (bool, error) {
	var count int64
	result := db.DB.Model(&model.User{}).Where("email = ?", email).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func CreateUser(user *model.User) error {
	result := db.DB.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func UpdateUser(user *model.User) error {
	oldUser, err := GetUserById(user.Id)
	if err != nil {
		return err
	}
	query := db.DB.Model(&oldUser).Where("id = ?", user.Id)
	if oldUser.Username != user.Username && user.Username != "" {
		query = query.Update("username", user.Username)
	}
	if oldUser.Email != user.Email && user.Email != "" {
		query = query.Update("email", user.Email)
	}

	if oldUser.Password != user.Password && user.Password != "" {
		query = query.Update("password", user.Password)
	}
	// 执行更新操作
	if query.Error != nil {
		return query.Error
	}
	return nil
}
