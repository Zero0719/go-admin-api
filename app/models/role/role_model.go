package role

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

type Role struct {
	models.BaseModel
	Name string `json:"name,omitempty"`
	Flag string `json:"flag,omitempty" gorm:"unique"`
	Description string `json:"description,omitempty"`
	Status int `json:"status,omitempty" gorm:"default:1"`
	models.CommonTimestampsField
}

func (r *Role) Create() (*Role, error) {
	err := database.DB.Create(&r).Error
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Role) Update(updateData map[string]interface{}) (*Role, error) {
	err := database.DB.Model(&r).Updates(updateData).Error
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Role) Delete() error {
	return database.DB.Delete(&r).Error
}