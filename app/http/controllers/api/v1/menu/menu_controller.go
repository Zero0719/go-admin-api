package menu

import (
	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/Zero0719/go-admin-api/app/requests"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
	menuService "github.com/Zero0719/go-admin-api/app/service/menu"
	"net/http"
)

type MenuController struct {
	v1.BaseAPIController
}

func (mc *MenuController) Create(c *gin.Context) {
	request := requests.MenuCreateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateMenuCreate); !ok {
		return
	}

	insertData := make(map[string]interface{})
	insertData["name"] = request.Name
	insertData["path"] = request.Path
	insertData["parent_id"] = request.ParentID
	insertData["rank"] = request.Rank
	insertData["status"] = request.Status
	insertData["component"] = request.Component
	insertData["icon"] = request.Icon

	menu, err := menuService.Create(insertData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, menu, "菜单创建成功")
}

func (mc *MenuController) Update(c *gin.Context) {
	request := requests.MenuUpdateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateMenuUpdate); !ok {
		return
	}

	updateData := make(map[string]interface{})
	updateData["id"] = request.ID
	updateData["name"] = request.Name
	updateData["path"] = request.Path
	updateData["parent_id"] = request.ParentID
	updateData["rank"] = request.Rank
	updateData["status"] = request.Status
	updateData["component"] = request.Component
	updateData["icon"] = request.Icon

	menu, err := menuService.Update(updateData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, menu, "菜单更新成功")
}

func (mc *MenuController) Delete(c *gin.Context) {
	request := requests.DeleteMenuRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateDeleteMenu); !ok {
		return
	}

	err := menuService.Delete(request.ID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "菜单删除成功")
}

func (mc *MenuController) List(c *gin.Context) {
	request := requests.ListMenuRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateListMenu); !ok {
		return
	}

	params := make(map[string]interface{})
	params["id"] = request.ID
	params["page"] = request.Page
	params["pageSize"] = request.PageSize
	params["name"] = request.Name
	params["parent_id"] = request.ParentID
	params["status"] = request.Status

	menus, total, err := menuService.GetList(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, gin.H{
		"lists": menus,
		"total": total,
	}, "菜单列表")
}