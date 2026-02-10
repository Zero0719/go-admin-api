package role

import (
	"errors"

	roleModel "github.com/Zero0719/go-admin-api/app/models/role"
)

func Create(data map[string]interface{}) (*roleModel.Role, error) {
	role := &roleModel.Role{}

	name, ok := data["name"].(string)
	if !ok {
		return nil, errors.New("角色名不能为空")
	}
	role.Name = name

	flag, ok := data["flag"].(string)
	if !ok {
		return nil, errors.New("标识不能为空")
	}
	role.Flag = flag

	description, ok := data["description"].(string)
	if ok {
		role.Description = description
	}

	if roleModel.GetByFlag(flag).ID > 0 {
		return nil, errors.New("标识已存在")
	}

	return role.Create()
}

func Update(data map[string]interface{}) (*roleModel.Role, error) {
	id, ok := data["id"].(uint64)
	if !ok {
		return nil, errors.New("ID不能为空")
	}

	role, err := roleModel.Get(id)
	if err != nil {
		return nil, err
	}
	if role.ID == 0 {
		return nil, errors.New("角色不存在")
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
	if ok {
		updateData["status"] = status
	}

	return role.Update(updateData)
}

func Delete(id uint64) error {
	role, err := roleModel.Get(id)
	if err != nil {
		return err
	}
	if role.ID == 0 {
		return errors.New("角色不存在")
	}
	return role.Delete()
}

func GetList(params map[string]interface{}) (roles []roleModel.Role, total int64, err error) {
	return roleModel.GetList(params)
}