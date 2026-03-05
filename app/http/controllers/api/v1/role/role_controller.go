package role

import (
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/Zero0719/go-admin-api/app/requests"
	roleService "github.com/Zero0719/go-admin-api/app/service/role"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type RoleController struct {
	v1.BaseAPIController
}

func (rc *RoleController) Create(c *gin.Context) {
	request := requests.RoleCreateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateRoleCreate); !ok {
		return
	}

	params := make(map[string]interface{})
	params["name"] = request.Name
	params["flag"] = request.Flag
	if request.Description != "" {
		params["description"] = request.Description
	}

	role, err := roleService.Create(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}
	response.Success(c, role, "角色创建成功")
}

func (rc *RoleController) Update(c *gin.Context) {
	request := requests.RoleUpdateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateRoleUpdate); !ok {
		return
	}

	params := make(map[string]interface{})
	if request.ID != 0 {
		params["id"] = request.ID
	}
	if request.Name != "" {
		params["name"] = request.Name
	}
	if request.Description != "" {
		params["description"] = request.Description
	}
	if request.Status != 0 {
		params["status"] = request.Status
	}

	role, err := roleService.Update(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}
	response.Success(c, role, "角色更新成功")
}

func (rc *RoleController) Delete(c *gin.Context) {
	request := requests.DeleteRoleRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateDeleteRole); !ok {
		return
	}

	err := roleService.Delete(request.ID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}
	response.Success(c, []string{}, "角色删除成功")
}

func (rc *RoleController) List(c *gin.Context) {
	request := requests.ListRoleRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateListRole); !ok {
		return
	}

	params := make(map[string]interface{})
	params["id"] = request.ID
	params["page"] = request.Page
	params["pageSize"] = request.PageSize
	params["name"] = request.Name
	params["flag"] = request.Flag
	params["status"] = request.Status

	roles, total, err := roleService.GetList(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}
	response.Success(c, gin.H{
		"lists": roles,
		"total": total,
	})
}

func (rc *RoleController) AssignPermission(c *gin.Context) {
	request := requests.AssignRolePermissionRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateAssignRolePermission); !ok {
		return
	}

	_, err := roleService.AssignPermission(request.RoleID, request.PermissionIDs)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "权限分配成功")
}

func (rc *RoleController) GetPermissionsForRole(c *gin.Context) {
	request := requests.GetPermissionsForRoleRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateGetPermissionsForRole); !ok {
		return
	}

	permissions, err := roleService.GetPermissionsForRole(request.RoleID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}	

	response.Success(c, permissions, "权限获取成功")
}