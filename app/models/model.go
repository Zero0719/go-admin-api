package models

import (
	"errors"
	"time"

	"github.com/Zero0719/go-admin-api/pkg/database"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID uint64 `gorm:"column:id;primaryKey;autoIncrement;" json:"id,omitempty"`
}

type CommonTimestampsField struct {
	CreatedAt time.Time `gorm:"column:created_at;index;" json:"created_at,omitempty"`
	UpdatedAt time.Time `gorm:"column:updated_at;index;" json:"updated_at,omitempty"`
}

func GetByID[T any](id uint64) (T, error) {
	var model T
	err := database.DB.Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model, errors.New("模型不存在")
		}
		return model, err
	}
	return model, nil
}

func Pageginate(params map[string]interface{}) (offset, limit int) {
	page, ok := params["page"].(int)
	if !ok || page <= 0 {
		page = 1
	}
	pageSize, ok := params["pageSize"].(int)
	if !ok || pageSize <= 0 {
		pageSize = 10
	}
	limit = pageSize
	offset = (page - 1) * limit
	return
}