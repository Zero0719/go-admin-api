package role

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

func GetByFlag(flag string) *Role {
	role := Role{}
	database.DB.Where("flag = ?", flag).Find(&role)
	return &role
}

func Get(id uint64) (*Role, error) {
	role, err := models.GetByID[Role](id)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func GetList(params map[string]interface{}) (roles []Role, total int64, err error) {
	offset, limit := models.Pageginate(params)

	query := database.DB.Model(Role{})

	if name, ok := params["name"].(string); ok && name != "" {
		query.Where("name = ?", name)
	}
	if flag, ok := params["flag"].(string); ok && flag != "" {
		query.Where("flag = ?", flag)
	}
	if status, ok := params["status"].(int); ok && status != 0 {
		query.Where("status = ?", status)
	}
	if id, ok := params["id"].(uint64); ok && id != 0 {
		query.Where("id = ?", id)
	}

	query.Count(&total)
	query.Offset(offset).Limit(limit).Order("id DESC").Find(&roles)
	return roles, total, nil
}

func GetByIDs(ids []uint64) ([]Role, error) {
	var roles []Role
	err := database.DB.Where("id IN ?", ids).Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func GetByFlags(flags []string) ([]Role, error) {
	var roles []Role
	err := database.DB.Where("flag IN ?", flags).Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}