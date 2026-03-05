package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type RoleCreateRequest struct {
	Name        string `json:"name" valid:"name"`
	Flag        string `json:"flag" valid:"flag"`
	Description string `json:"description" valid:"description"`
}

func ValidateRoleCreate(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"name": []string{"required", "min:3", "max:30"},
		"flag": []string{"required", "min:3", "max:30"},
	}

	messages := govalidator.MapData{
		"name": []string{"required:角色名不能为空", "min:角色名长度不能小于3", "max:角色名长度不能大于30"},
		"flag": []string{"required:标识不能为空", "min:标识长度不能小于3", "max:标识长度不能大于30"},
	}

	return validate(data, rules, messages)
}

type RoleUpdateRequest struct {
	ID          uint64 `json:"id,omitempty" valid:"id"`
	Name        string `json:"name,omitempty" valid:"name"`
	Description string `json:"description,omitempty" valid:"description"`
	Status      int   `json:"status,omitempty" valid:"status"`
}

func ValidateRoleUpdate(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id":     []string{"required", "numeric"},
		"name":   []string{"required", "min:3", "max:30"},
		"status": []string{"in:-1,1"},
	}

	messages := govalidator.MapData{
		"id":     []string{"required:ID不能为空", "numeric:ID格式不正确"},
		"name":   []string{"required:角色名不能为空", "min:角色名长度不能小于3", "max:角色名长度不能大于30"},
		"status": []string{"in:状态只能为-1或1"},
	}

	return validate(data, rules, messages)
}

type DeleteRoleRequest struct {
	ID uint64 `json:"id,omitempty" valid:"id"`
}

func ValidateDeleteRole(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"id": []string{"required:ID不能为空", "numeric:ID格式不正确"},
	}

	return validate(data, rules, messages)
}

type ListRoleRequest struct {
	ID       uint64 `json:"id,omitempty" valid:"id"`
	Page     int    `json:"page,omitempty" valid:"page"`
	PageSize int    `json:"pageSize,omitempty" valid:"pageSize"`
	Name     string `json:"name,omitempty" valid:"name"`
	Flag     string `json:"flag,omitempty" valid:"flag"`
	Description string `json:"description,omitempty" valid:"description"`
	Status      int   `json:"status,omitempty" valid:"status"`
}

func ValidateListRole(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"numeric"},
		"page": []string{"numeric"},
		"pageSize": []string{"numeric"},
	}

	messages := govalidator.MapData{
		"id": []string{"numeric:ID格式不正确"},
		"page": []string{"numeric:页码格式不正确"},
		"pageSize": []string{"numeric:每页数量格式不正确"},
	}

	return validate(data, rules, messages)
}

type AssignRolePermissionRequest struct {
	RoleID uint64 `json:"role_id,omitempty" valid:"role_id"`
	PermissionIDs []uint64 `json:"permission_ids,omitempty"`
}

func ValidateAssignRolePermission(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"role_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"role_id": []string{"required:角色ID不能为空", "numeric:角色ID格式不正确"},
	}

	return validate(data, rules, messages)
}

type GetPermissionsForRoleRequest struct {
	RoleID uint64 `json:"role_id,omitempty" valid:"role_id"`
}

func ValidateGetPermissionsForRole(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"role_id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"role_id": []string{"required:角色ID不能为空", "numeric:角色ID格式不正确"},
	}

	return validate(data, rules, messages)
}
