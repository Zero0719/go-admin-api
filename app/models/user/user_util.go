package user

import (
	"github.com/Zero0719/go-admin-api/pkg/database"
	"github.com/Zero0719/go-admin-api/pkg/hash"
)

func IsEmailExist(email string) bool {
	var count int64
	database.DB.Model(User{}).Where("email = ?", email).Count(&count)
	return count > 0
}

func Get(idstr string) (userModel User) {
	database.DB.Where("id = ?", idstr).First(&userModel)
	return
}

func BcryptHash(password string) string {
	return hash.BcryptHash(password)
}

func VerifyPassword(password, hashedPassword string) bool {
	return hash.BcryptCheck(password, hashedPassword)
}

func GetByName(name string) (userModel User) {
	database.DB.Where("name = ?", name).Find(&userModel)
	return
}

func Update(data map[string]interface{}) (*User, error) {
	var user = &User{}
	err := database.DB.Model(&user).Updates(data).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}