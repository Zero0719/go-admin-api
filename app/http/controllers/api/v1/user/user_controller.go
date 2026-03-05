package user

import (
	"fmt"
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/Zero0719/go-admin-api/app/requests"
	userService "github.com/Zero0719/go-admin-api/app/service/user"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	v1.BaseAPIController
}

func (uc *UserController) Create(c *gin.Context) {
	request := requests.UserCreateRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateUserCreate); !ok {
		return
	}

	insertData := make(map[string]interface{})
	if request.Name != "" {
		insertData["name"] = request.Name
	}
	if request.Email != "" {
		insertData["email"] = request.Email
	}
	if request.Password != "" {
		insertData["password"] = request.Password
	}
	
	user, err := userService.Create(insertData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, user, "用户创建成功")
}

func (uc *UserController) Update(c *gin.Context) {
	request := requests.UpdateUserRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateUpdateUser); !ok {
		return
	}

	updateData := make(map[string]interface{})
	updateData["id"] = request.ID
	if request.Email != "" {
		updateData["email"] = request.Email
	}
	if request.Phone != "" {
		updateData["phone"] = request.Phone
	}

	user, err := userService.Update(updateData)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, user, "用户更新成功")
}

func (uc *UserController) Delete(c *gin.Context) {
	request := requests.DeleteUserRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateDeleteUser); !ok {
		return
	}

	err := userService.Delete(request.ID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "用户删除成功")
}

func (uc *UserController) List(c *gin.Context) {
	request := requests.ListUserRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateListUser); !ok {
		return
	}

	params := make(map[string]interface{})
	params["id"] = request.ID
	params["page"] = request.Page
	params["pageSize"] = request.PageSize
	params["name"] = request.Name
	params["email"] = request.Email
	params["phone"] = request.Phone

	users, total, err := userService.GetList(params)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, gin.H{
		"lists": users,
		"total": total,
	})
}

func (uc *UserController) AssignRole(c *gin.Context) {
	request := requests.AssignRoleRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateAssignRole); !ok {
		return
	}
	fmt.Println(request.RoleIDs)

	_, err := userService.AssignRole(request.UserID, request.RoleIDs)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "角色分配成功")
}

func (uc *UserController) AssignPermission(c *gin.Context) {
	request := requests.AssignPermissionRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateAssignPermission); !ok {
		return
	}
	fmt.Println(request.PermissionIDs)

	_, err := userService.AssignPermission(request.UserID, request.PermissionIDs)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, []string{}, "权限分配成功")
}

func (uc *UserController) GetRolesForUser(c *gin.Context) {
	request := requests.GetRolesForUserRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateGetRolesForUser); !ok {
		return
	}

	roles, err := userService.GetRolesForUser(request.UserID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, roles, "角色获取成功")
}

func (uc *UserController) GetPermissionsForUser(c *gin.Context) {
	request := requests.GetPermissionsForUserRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateGetPermissionsForUser); !ok {
		return
	}
	fmt.Println(request.UserID)

	permissions, err := userService.GetPermissionsForUser(request.UserID)
	if err != nil {
		response.Error(c, err, http.StatusForbidden)
		return
	}

	response.Success(c, permissions, "权限获取成功")
}