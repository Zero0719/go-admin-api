package permission

import (
	"errors"

	permissionModel "github.com/Zero0719/go-admin-api/app/models/permission"
)

func Create(data map[string]interface{}) (*permissionModel.Permission, error) {
	permission := &permissionModel.Permission{}

	name, ok := data["name"].(string)
	if !ok {
		return nil, errors.New("权限名不能为空")
	}
	permission.Name = name

	flag, ok := data["flag"].(string)
	if !ok {
		return nil, errors.New("标识不能为空")
	}
	permission.Flag = flag

	if permissionModel.GetByFlag(flag).ID > 0 {
		return nil, errors.New("标识已存在")
	}

	description, ok := data["description"].(string)
	if ok {
		permission.Description = description
	}

	return permission.Create()
}

func Update(data map[string]interface{}) (*permissionModel.Permission, error) {
	id, ok := data["id"].(uint64)
	if !ok {
		return nil, errors.New("ID不能为空")
	}

	permission, err := permissionModel.Get(id)
	if err != nil {
		return nil, err
	}
	if permission.ID == 0 {
		return nil, errors.New("权限不存在")
	}

	updateData := make(map[string]interface{})
	name, ok := data["name"].(string)
	if ok {
		updateData["name"] = name
	}

	description, ok := data["description"].(string)
	if ok {
		updateData["description"] = description
	}

	status, ok := data["status"].(int)
	if ok && status != 0 {
		updateData["status"] = status
	}

	return permission.Update(updateData)
}

func Delete(id uint64) error {
	permission, err := permissionModel.Get(id)
	if err != nil {
		return err
	}
	if permission.ID == 0 {
		return errors.New("权限不存在")
	}
	return permission.Delete()
}

func GetList(params map[string]interface{}) (permissions []permissionModel.Permission, total int64, err error) {
	return permissionModel.GetList(params)
}