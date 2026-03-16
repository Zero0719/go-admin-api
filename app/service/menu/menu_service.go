package menu

import (
	"errors"
	menuModel "github.com/Zero0719/go-admin-api/app/models/menu"
)

func Create(data map[string]interface{}) (*menuModel.Menu, error) {
	menu := &menuModel.Menu{}
	name, ok := data["name"].(string)
	if !ok {
		return nil, errors.New("菜单名称不能为空")
	}
	menu.Name = name

	parentID, ok := data["parent_id"].(uint64)
	if !ok {
		return nil, errors.New("父级菜单ID不能为空")
	}
	if parentID > 0 {
		parentMenu, err := menuModel.GetByID(parentID)
		if err != nil {
			return nil, err
		}
		if parentMenu.ID == 0 {
			return nil, errors.New("父级菜单不存在")
		}
	}
	menu.ParentID = parentID

	if _, err := menu.Create(); err != nil {
		return nil, err
	}
	return menu, nil
}

func Update(data map[string]interface{}) (*menuModel.Menu, error) {
	id, ok := data["id"].(uint64)
	if !ok {
		return nil, errors.New("ID不能为空")
	}

	menu, err := menuModel.GetByID(id)
	if err != nil {
		return nil, err
	}
	if menu.ID == 0 {
		return nil, errors.New("菜单不存在")
	}

	updateData := make(map[string]interface{})
	name, ok := data["name"].(string)
	if ok {
		updateData["name"] = name
	}

	path, ok := data["path"].(string)
	if ok {
		updateData["path"] = path
	}

	parentID, ok := data["parent_id"].(uint64)
	if ok {
		updateData["parent_id"] = parentID
	}

	rank, ok := data["rank"].(int)
	if ok {
		updateData["rank"] = rank
	}

	status, ok := data["status"].(int)
	if ok {
		updateData["status"] = status
	}

	component, ok := data["component"].(string)
	if ok {
		updateData["component"] = component
	}

	icon, ok := data["icon"].(string)
	if ok {
		updateData["icon"] = icon
	}
	return menu.Update(updateData)
}

func Delete(id uint64) error {
	menu, err := menuModel.GetByID(id)
	if err != nil {
		return err
	}
	if menu.ID == 0 {
		return errors.New("菜单不存在")
	}
	return menu.Delete()
}

func GetList(params map[string]interface{}) (menus []menuModel.Menu, total int64, err error) {
	return menuModel.GetList(params)
}