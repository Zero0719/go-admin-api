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

func VerifyPassword(password, hashedPassword string) bool {
	return hash.BcryptCheck(password, hashedPassword)
}

func GetByName(name string) (userModel User) {
	database.DB.Where("name = ?", name).Find(&userModel)
	return
}