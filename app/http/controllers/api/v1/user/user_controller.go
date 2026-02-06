package user

import (
	v1 "github.com/Zero0719/go-admin-api/app/http/controllers/api/v1"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	v1.BaseAPIController
}

func (uc *UserController) Create(c *gin.Context) {
	
}