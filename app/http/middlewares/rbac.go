package middlewares

import (
	"errors"
	"fmt"
	"net/http"

	userService "github.com/Zero0719/go-admin-api/app/service/user"
	"github.com/Zero0719/go-admin-api/pkg/auth"
	"github.com/Zero0719/go-admin-api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

func RBAC() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := auth.CurrentUserID(c)
		fmt.Println(userID)
		if userID == 0 {
			response.Error(c, errors.New("请先登录"), http.StatusUnauthorized)
			return
		}

		// 获取method与uri
		method := c.Request.Method
		uri := c.Request.URL.Path

		fmt.Println(method, uri)
		hasPermission, err := userService.HasPermission(cast.ToUint64(userID), method, uri)
		fmt.Println(hasPermission)
		if err != nil {
			response.Error(c, err, http.StatusForbidden)
			return
		}
		if !hasPermission {
			response.Error(c, errors.New("权限不足"), http.StatusForbidden)
			return
		}
		c.Next()
	}
}