package auth

import (
	"errors"
	"fmt"
	"net/http"

	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	userModel "github.com/Zero0719/go-admin-api/app/models/user"
	"github.com/Zero0719/go-admin-api/app/requests"
	"github.com/Zero0719/go-admin-api/pkg/auth"
	"github.com/Zero0719/go-admin-api/pkg/jwt"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

type AuthController struct {
	v1.BaseAPIController
}

func (ac *AuthController) Login(c *gin.Context) {
	request := requests.LoginRequest{}
	if ok := requests.Validate(c, &request, requests.ValidateLogin); !ok {
		return
	}

	user := userModel.GetByName(request.Name)
	if user.ID == 0 {
		response.Error(c, errors.New("用户名或密码错误"), http.StatusUnauthorized)
		return
	}

	if !userModel.VerifyPassword(request.Password, user.Password) {
		response.Error(c, errors.New("用户名或密码错误"), http.StatusUnauthorized)
		return
	}

	jwtInstance := jwt.NewJWT()
	token := jwtInstance.IssueToken(cast.ToString(user.ID))

	expiredAt := jwtInstance.GetTokenExpiredAt(token)

	response.Success(c, gin.H{
		"accessToken": token,
		"refreshToken": token,
		"expires": expiredAt.Format("2006/01/02 15:04:05"),
		"avatar": "",
		"username": user.Name,
		"nickname": "",
		"roles": []string{},
		"permissions": []string{},
	}, "登录成功")
}

func (ac *AuthController) Me(c *gin.Context) {
	fmt.Println("Me")
	fmt.Println(c.GetString("current_user_id"))
	currentUser := auth.CurrentUser(c)
	if currentUser.ID == 0 {
		response.Error(c, errors.New("用户不存在"), http.StatusUnauthorized)
		return
	}
	response.Success(c, currentUser)
}