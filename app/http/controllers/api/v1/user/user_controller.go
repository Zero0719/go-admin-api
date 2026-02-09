package user

import (
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/Zero0719/go-admin-api/app/requests"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
	userService "github.com/Zero0719/go-admin-api/app/service/user"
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