package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type LoginRequest struct {
	Name    string `json:"name,omitempty" valid:"name"`
	Password string `json:"password,omitempty" valid:"password"`
}

func ValidateLogin(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"name": []string{"required", "min:3", "max:30"},
		"password": []string{"required", "min:6"},
	}

	messages := govalidator.MapData{
		"name": []string{
			"required:用户名 为必填项",
			"min:用户名 长度需大于 3",
			"max:用户名 长度需小于 30",
		},
		"password": []string{
			"required:密码 为必填项",
			"min:密码 长度需大于 6",
		},
	}

	return validate(data, rules, messages)
}