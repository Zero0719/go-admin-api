package menu

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

func GetByID(id uint64) (*Menu, error) {
	menu, err := models.GetByID[Menu](id)
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func GetList(params map[string]interface{}) (menus []Menu, total int64, err error) {
	offset, limit := models.Pageginate(params)

	query := database.DB.Model(Menu{})

	if name, ok := params["name"].(string); ok && name != "" {
		query.Where("name = ?", name)
	}

	if path, ok := params["path"].(string); ok && path != "" {
		query.Where("path = ?", path)
	}

	if parentID, ok := params["parent_id"].(uint64); ok && parentID != 0 {
		query.Where("parent_id = ?", parentID)
	}

	if rank, ok := params["rank"].(int); ok && rank != 0 {
		query.Where("rank = ?", rank)
	}

	if status, ok := params["status"].(int); ok && status != 0 {
		query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Offset(offset).Limit(limit).Order("id DESC").Find(&menus)
	return menus, total, nil
}