package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type MenuCreateRequest struct {
	Name string `json:"name,omitempty" valid:"name"`
	Path string `json:"path,omitempty" valid:"path"`
	ParentID uint64 `json:"parent_id,omitempty" valid:"parent_id"`
	Rank int `json:"rank,omitempty" valid:"rank"`
	Status int `json:"status,omitempty" valid:"status"`
	Component string `json:"component,omitempty" valid:"component"`
	Icon string `json:"icon,omitempty" valid:"icon"`
}

func ValidateMenuCreate(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"name": []string{"required", "min:2", "max:30"},
	}

	messages := govalidator.MapData{
		"name": []string{"required:菜单名称不能为空", "min:菜单名称长度不能小于3", "max:菜单名称长度不能大于30"},
	}

	return validate(data, rules, messages)
}

type MenuUpdateRequest struct {
	ID uint64 `json:"id,omitempty" valid:"id"`
	Name string `json:"name,omitempty" valid:"name"`
	Path string `json:"path,omitempty" valid:"path"`
	ParentID uint64 `json:"parent_id,omitempty" valid:"parent_id"`
	Rank int `json:"rank,omitempty" valid:"rank"`
	Status int `json:"status,omitempty" valid:"status"`
	Component string `json:"component,omitempty" valid:"component"`
	Icon string `json:"icon,omitempty" valid:"icon"`
}

func ValidateMenuUpdate(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"required", "numeric"},
		"name": []string{"required", "min:2", "max:30"},
	}

	messages := govalidator.MapData{
		"id": []string{"required:ID不能为空", "numeric:ID格式不正确"},
		"name": []string{"required:菜单名称不能为空", "min:菜单名称长度不能小于3", "max:菜单名称长度不能大于30"},
	}
	return validate(data, rules, messages)
}

type DeleteMenuRequest struct {
	ID uint64 `json:"id,omitempty" valid:"id"`
}

func ValidateDeleteMenu(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id": []string{"required", "numeric"},
	}

	messages := govalidator.MapData{
		"id": []string{"required:ID不能为空", "numeric:ID格式不正确"},
	}
	return validate(data, rules, messages)
}

type ListMenuRequest struct {
	ID uint64 `json:"id,omitempty" valid:"id"`
	Page int `json:"page,omitempty" valid:"page"`
	PageSize int `json:"pageSize,omitempty" valid:"pageSize"`
	Name string `json:"name,omitempty" valid:"name"`
	ParentID uint64 `json:"parent_id,omitempty" valid:"parent_id"`
	Status int `json:"status,omitempty" valid:"status"`
}

func ValidateListMenu(data interface{}, c *gin.Context) map[string][]string {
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

