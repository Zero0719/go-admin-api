package user

import (
	"errors"
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	userModel "github.com/Zero0719/go-admin-api/app/models/user"
	"github.com/Zero0719/go-admin-api/app/requests"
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

	checkUserNameExist := userModel.GetByName(request.Name)
	if checkUserNameExist.ID > 0 {
		response.Error(c, errors.New("用户名已存在"), http.StatusForbidden)
		return
	}

	newUser := userModel.User{
		Name: request.Name,
		Email: request.Email,
		Password: request.Password,
	}

	err := newUser.Create()
	if err != nil {
		response.Error(c, err, http.StatusInternalServerError)
		return
	}

	response.Success(c, nil, "用户创建成功")
}