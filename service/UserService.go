package service

import (
	"GinBlog/dao"
	"GinBlog/model"
	"GinBlog/utils"
	"errors"
)

func GetUserById(userId int64) (*model.User, error) {
	user, err := dao.GetUserById(userId)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByUsername(username string) (*model.User, error) {
	user, err := dao.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByEmail(email string) (*model.User, error) {
	user, err := dao.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func CreateUser(user *model.User) error {
	if user == nil {
		return nil
	}
	// 检查用户名是否已存在
	if exists, _ := CheckUsernameExists(user.Username); exists {
		return errors.New("username already exists")
	}
	// 检查邮箱是否已存在
	if exists, _ := CheckEmailExists(user.Email); exists {
		return errors.New("email already exists")
	}
	// 加密密码
	hashedPassword, err := utils.EncryptPassword(user.Password)
	if err != nil {
		return errors.New("server error")
	}
	user.Password = hashedPassword
	// 创建用户
	err = dao.CreateUser(user)
	if err != nil {
		return errors.New("failed to create user")
	}
	return nil
}

func CheckUsernameExists(username string) (bool, error) {
	exists, err := dao.CheckUsernameExists(username)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func CheckEmailExists(email string) (bool, error) {
	exists, err := dao.CheckEmailExists(email)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func UpdateUser(user *model.User) error {
	user.Password, _ = utils.EncryptPassword(user.Password)
	err := dao.UpdateUser(user)
	if err != nil {
		return errors.New("failed to update user")
	}
	return nil
}
