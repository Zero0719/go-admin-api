package permission

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

type Permission struct {
	models.BaseModel
	Name string `json:"name,omitempty"`
	Flag string `json:"flag,omitempty"`
	Description string `json:"description,omitempty"`
	Status int `json:"status,omitempty" gorm:"default:1"`
	models.CommonTimestampsField
}

func (p *Permission) Create() (*Permission, error) {
	err := database.DB.Create(&p).Error
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Permission) Update(updateData map[string]interface{}) (*Permission, error) {
	err := database.DB.Model(&p).Updates(updateData).Error
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Permission) Delete() error {
	return database.DB.Delete(&p).Error
}