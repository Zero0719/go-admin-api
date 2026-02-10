package user

import (
	"github.com/Zero0719/go-admin-api/app/models"
	"github.com/Zero0719/go-admin-api/pkg/database"
	"github.com/Zero0719/go-admin-api/pkg/hash"
)

func IsEmailExist(email string) bool {
	var count int64
	database.DB.Model(User{}).Where("email = ?", email).Count(&count)
	return count > 0
}

func Get(id uint64) (*User, error) {
	user, err := models.GetByID[User](id)
	if err != nil {
		return nil, err
	}
	return &user, nil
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

func GetList(params map[string]interface{}) (users []User, total int64, err error) {
	offset, limit := models.Pageginate(params)

	query := database.DB.Model(User{})

	if name, ok := params["name"].(string); ok && name != "" {
		query.Where("name = ?", name)
	}
	if email, ok := params["email"].(string); ok && email != "" {
		query.Where("email = ?", email)
	}
	if phone, ok := params["phone"].(string); ok && phone != "" {
		query.Where("phone = ?", phone)
	}

	query.Count(&total)
	query.Offset(offset).Limit(limit).Order("id DESC").Find(&users)
	return users, total, nil
}
