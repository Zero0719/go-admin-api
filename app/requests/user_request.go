package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type UserCreateRequest struct {
	Name     string `json:"name,omitempty" valid:"name"`
	Email    string `json:"email,omitempty" valid:"email"`
	Password string `json:"password,omitempty" valid:"password"`
	PasswordConfirm string `json:"password_confirm,omitempty" valid:"password_confirm"`
}

func ValidateUserCreate(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"name": []string{"required", "min:3", "max:30"},
		"email": []string{"required", "min:4", "max:30", "email"},
		"password": []string{"required", "min:6"},
		"password_confirm": []string{"required", "min:6"},
	}

	messages := govalidator.MapData{
		"name": []string{
			"required:用户名 为必填项",
			"min:用户名 长度需大于 3",
			"max:用户名 长度需小于 30",
		},
		"email": []string{
			"required:Email 为必填项",
			"min:Email 长度需大于 4",
			"max:Email 长度需小于 30",
			"email:Email 格式不正确",
		},
		"password": []string{
			"required:密码 为必填项",
			"min:密码 长度需大于 6",
		},
		"password_confirm": []string{
			"required:密码确认 为必填项",
			"min:密码确认 长度需大于 6",
		},
	}



	errs :=validate(data, rules, messages)

	if (data.(*UserCreateRequest).Password != data.(*UserCreateRequest).PasswordConfirm) {
		errs["password_confirm"] = append(errs["password_confirm"], "密码确认与密码不一致")
	}

	return errs
}
