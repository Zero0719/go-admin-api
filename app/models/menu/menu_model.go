package menu

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
)

type Menu struct {
	models.BaseModel
	Name string `json:"name,omitempty"`
	Path string `json:"path,omitempty"`
	ParentID uint64 `json:"parent_id,omitempty"`
	Rank int `json:"rank,omitempty"`
	Status int `json:"status,omitempty"`
	Component string `json:"component,omitempty"`
	Icon string `json:"icon,omitempty"`
	models.CommonTimestampsField
}


func (m *Menu) Create() (*Menu, error) {
	err := database.DB.Create(&m).Error
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Menu) Update(updateData map[string]interface{}) (*Menu, error) {
	err := database.DB.Model(&m).Updates(updateData).Error
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Menu) Delete() error {
	return database.DB.Delete(&m).Error
}