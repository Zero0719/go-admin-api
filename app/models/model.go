package models

import (
	"time"
)

type BaseModel struct {
	ID uint64 `gorm:"column:id;primaryKey;autoIncrement;" json:"id,omitempty"`
}

type CommonTimestampsField struct {
	CreatedAt time.Time `gorm:"column:created_at;index;" json:"created_at,omitempty"`
	UpdatedAt time.Time `gorm:"column:updated_at;index;" json:"updated_at,omitempty"`
}

func Pageginate(params map[string]interface{}) (offset, limit int) {
	page, ok := params["page"].(int)
	if !ok {
		page = 1
	}
	pageSize, ok := params["pageSize"].(int)
	if !ok {
		pageSize = 10
	}
	limit = pageSize
	offset = (page - 1) * limit
	return
}