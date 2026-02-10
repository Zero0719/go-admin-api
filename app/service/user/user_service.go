package user

import (
	"errors"

	userModel "github.com/Zero0719/go-admin-api/app/models/user"
)

/**
 * @description: 创建用户
 * @param {map[string]interface{}} data
 * @return {*userModel.User, error}
 */
func Create(data map[string]interface{}) (*userModel.User, error) {
	user := &userModel.User{}
	name, ok := data["name"].(string)
	if !ok {
		return nil, errors.New("用户名不能为空")
	}
	user.Name = name
	
	email, ok := data["email"].(string)
	if !ok {
		return nil, errors.New("邮箱不能为空")
	}
	user.Email = email
	
	password, ok := data["password"].(string)
	if !ok {
		return nil, errors.New("密码不能为空")
	}
	user.Password = password
	
	if userModel.GetByName(name).ID > 0 {
		return nil, errors.New("用户名已存在")
	}

	if phone, ok := data["phone"].(string); ok {
		user.Phone = phone
	}

	return user.Create()
}

/**
 * @description: 更新用户
 * @param {map[string]interface{}} data
 * @return {*userModel.User, error}
 */
func Update(data map[string]interface{}) (*userModel.User, error) {
	id, ok := data["id"].(uint64)
	if !ok {
		return nil, errors.New("ID不能为空")
	}

	user, err := userModel.Get(id)
	if err != nil {
		return nil, err
	}
	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	updateData := make(map[string]interface{})
	if email, ok := data["email"].(string); ok {
		updateData["email"] = email
	}
	if phone, ok := data["phone"].(string); ok {
		updateData["phone"] = phone
	}

	return user.Update(updateData)
}

func Delete(id uint64) error {
	user, err := userModel.Get(id)
	if err != nil {
		return errors.New("获取用户失败")
	}
	if user.ID == 0 {
		return errors.New("用户不存在")
	}

	return user.Delete()
}

func GetList(params map[string]interface{}) (users []userModel.User, total int64, err error) {
	return userModel.GetList(params)
}