package permission

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

func Get(id uint64) (*Permission, error) {
	permission, err := models.GetByID[Permission](id)
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func GetByFlag(flag string) *Permission {
	permission := Permission{}
	database.DB.Where("flag = ?", flag).Find(&permission)
	return &permission
}

func GetList(params map[string]interface{}) (permissions []Permission, total int64, err error) {
	offset, limit := models.Pageginate(params)

	query := database.DB.Model(Permission{})

	if name, ok := params["name"].(string); ok && name != "" {
		query.Where("name = ?", name)
	}

	if flag, ok := params["flag"].(string); ok && flag != "" {
		query.Where("flag = ?", flag)
	}

	if status, ok := params["status"].(int); ok && status != 0 {
		query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Offset(offset).Limit(limit).Order("id DESC").Find(&permissions)
	return permissions, total, nil
}

func GetByIDs(ids []uint64) ([]Permission, error) {
	var permissions []Permission
	err := database.DB.Where("id IN ?", ids).Find(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

func GetByFlags(flags []string) ([]Permission, error) {
	var permissions []Permission
	err := database.DB.Where("flag IN ?", flags).Find(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}