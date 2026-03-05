package routes

import (
	"net/http"

	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/auth"
	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/permission"
	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/role"
	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/user"
	"github.com/Zero0719/go-admin-api/app/http/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAPIRoutes(router *gin.Engine) {
    v1 := router.Group("/v1")
    {
        authController := new(auth.AuthController)
        userController := new(user.UserController)
        roleController := new(role.RoleController)
        permissionController := new(permission.PermissionController)

        authGroup := v1.Group("/").Use(middlewares.AuthJWT())
        {
            authGroup.GET("me", authController.Me)
            authGroup.POST("users/create", userController.Create)
            authGroup.POST("users/update", userController.Update)
            authGroup.POST("users/delete", userController.Delete)
            authGroup.POST("users/list", userController.List)

            authGroup.POST("roles/create", roleController.Create)
            authGroup.POST("roles/update", roleController.Update)
            authGroup.POST("roles/delete", roleController.Delete)
            authGroup.POST("roles/list", roleController.List)

            authGroup.POST("permissions/create", permissionController.Create)
            authGroup.POST("permissions/update", permissionController.Update)
            authGroup.POST("permissions/delete", permissionController.Delete)
            authGroup.POST("permissions/list", permissionController.List)

            authGroup.POST("users/assign-role", userController.AssignRole)
            authGroup.POST("users/assign-permission", userController.AssignPermission)
            authGroup.POST("users/get-roles", userController.GetRolesForUser)
            authGroup.POST("users/get-permissions", userController.GetPermissionsForUser)
            authGroup.POST("roles/assign-permission", roleController.AssignPermission)
            authGroup.POST("roles/get-permissions", roleController.GetPermissionsForRole)
        }

        guestGroup := v1.Group("/").Use(middlewares.GuestJWT())
        {
            guestGroup.POST("login", authController.Login)

            guestGroup.GET("", func(c *gin.Context) {
                c.JSON(http.StatusOK, gin.H{
                    "Hello": "World!",
                })
            })
        }
    }
}