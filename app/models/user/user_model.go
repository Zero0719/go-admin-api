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

func (u *User) Create() (*User, error) {
	err := database.DB.Create(&u).Error
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (u *User) Update(updateData map[string]interface{}) (*User, error) {
	err := database.DB.Model(&u).Updates(updateData).Error
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (u *User) Delete() error {
	return database.DB.Delete(&u).Error
}