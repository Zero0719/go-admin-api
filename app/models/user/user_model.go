package user

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
	"github.com/Zero0719/go-admin-api/pkg/hash"
	"gorm.io/gorm"
)

type User struct {
	models.BaseModel
	
	Name     string `json:"name,omitempty"`
    Email    string `json:"-"`
    Phone    string `json:"-"`
    Password string `json:"-"`

	models.CommonTimestampsField
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.Password = hash.BcryptHash(u.Password)
	return
}

func (u *User) Create() error {
	return database.DB.Create(&u).Error
}