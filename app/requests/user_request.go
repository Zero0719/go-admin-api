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
			"required:邮箱 为必填项",
			"min:邮箱 长度需大于 4",
			"max:邮箱 长度需小于 30",
			"email:邮箱 格式不正确",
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

type UpdateUserRequest struct {
	ID       uint64 `json:"id,omitempty" valid:"id"`
	Email    string `json:"email,omitempty" valid:"email"`
	Phone    string `json:"phone,omitempty" valid:"phone"`
}

func ValidateUpdateUser(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"required", "numeric"},
		"email": []string{"required", "min:4", "max:30", "email"},
	}

	messages := govalidator.MapData{
		"id": []string{
			"required:ID 为必填项",
			"numeric:ID 格式不正确",
		},
		"email": []string{
			"required:邮箱 为必填项",
			"min:邮箱 长度需大于 4",
			"max:邮箱 长度需小于 30",
			"email:邮箱 格式不正确",
		},
	}

	return validate(data, rules, messages)
}

type DeleteUserRequest struct {
	ID uint64 `json:"id,omitempty" valid:"id"`
}

func ValidateDeleteUser(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"id": []string{
			"required:ID 为必填项",
			"numeric:ID 格式不正确",
		},
	}

	return validate(data, rules, messages)
}

type ListUserRequest struct {
	ID       uint64 `json:"id,omitempty"`
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"pageSize,omitempty"`
	Name     string `json:"name,omitempty"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

func ValidateListUser(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"numeric"},
		"page": []string{"numeric"},
		"pageSize": []string{"numeric"},
		"name": []string{"string"},
		"email": []string{"string"},
		"phone": []string{"string"},
	}

	messages := govalidator.MapData{
		"id": []string{
			"numeric:ID 格式不正确",
		},
		"page": []string{
			"numeric:页码 格式不正确",
		},
		"pageSize": []string{
			"numeric:每页数量 格式不正确",
		},
	}
	return validate(data, rules, messages)
}

type AssignRoleRequest struct {
	UserID  uint64   `json:"user_id,omitempty" valid:"user_id"`
	RoleIDs []uint64 `json:"role_ids,omitempty"`
}

func ValidateAssignRole(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"user_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"user_id": []string{
			"required:用户ID 为必填项",
			"numeric:用户ID 格式不正确",
		},
	}

	return validate(data, rules, messages)
}

type AssignPermissionRequest struct {
	UserID  uint64   `json:"user_id,omitempty" valid:"user_id"`
	PermissionIDs []uint64 `json:"permission_ids,omitempty"` 
}

func ValidateAssignPermission(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"user_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"user_id": []string{
			"required:用户ID 为必填项",
			"numeric:用户ID 格式不正确",
		},
	}

	return validate(data, rules, messages)
}

type GetRolesForUserRequest struct {
	UserID uint64 `json:"user_id,omitempty" valid:"user_id"`
}

func ValidateGetRolesForUser(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"user_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"user_id": []string{
			"required:用户ID 为必填项",
			"numeric:用户ID 格式不正确",
		},
	}

	return validate(data, rules, messages)
}

type GetPermissionsForUserRequest struct {
	UserID uint64 `json:"user_id,omitempty" valid:"user_id"`
}

func ValidateGetPermissionsForUser(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"user_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"user_id": []string{
			"required:用户ID 为必填项",
			"numeric:用户ID 格式不正确",
		},
	}

	return validate(data, rules, messages)
}