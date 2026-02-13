package permission

import (
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/Zero0719/go-admin-api/app/requests"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"

	permissionService "github.com/Zero0719/go-admin-api/app/service/permission"
)

type PermissionController struct {
	v1.BaseAPIController
}

func (pc *PermissionController) Create(c *gin.Context) {
	request := requests.PermissionCreateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidatePermissionCreate); !ok {
		return
	}

	insertData := make(map[string]interface{})
	insertData["name"] = request.Name
	insertData["flag"] = request.Flag
	if request.Description != "" {
		insertData["description"] = request.Description
	}

	permission, err := permissionService.Create(insertData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, permission, "权限创建成功")
}

func (pc *PermissionController) Update(c *gin.Context) {
	request := requests.PermissionUpdateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidatePermissionUpdate); !ok {
		return
	}

	updateData := make(map[string]interface{})
	updateData["id"] = request.ID
	if request.Name != "" {
		updateData["name"] = request.Name
	}

	if request.Description != "" {
		updateData["description"] = request.Description
	}
	if request.Status != 0 {
		updateData["status"] = request.Status
	}

	permission, err := permissionService.Update(updateData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, permission, "权限更新成功")
}

func (pc *PermissionController) Delete(c *gin.Context) {
	request := requests.DeletePermissionRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateDeletePermission); !ok {
		return
	}

	err := permissionService.Delete(request.ID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "权限删除成功")
}

func (pc *PermissionController) List(c *gin.Context) {
	request := requests.ListPermissionRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateListPermission); !ok {
		return
	}

	params := make(map[string]interface{})
	if request.ID != 0 {
		params["id"] = request.ID
	}
	if request.Page != 0 {
		params["page"] = request.Page
	}
	if request.PageSize != 0 {
		params["pageSize"] = request.PageSize
	}
	if request.Name != "" {
		params["name"] = request.Name
	}
	if request.Flag != "" {
		params["flag"] = request.Flag
	}
	if request.Status != 0 {
		params["status"] = request.Status
	}

	permissions, total, err := permissionService.GetList(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, gin.H{
		"lists": permissions,
		"total": total,
	}, "权限列表")
}