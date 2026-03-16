package routes

import (
	"net/http"

	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/auth"
	"github.com/Zero0719/go-admin-api/app/http/controllers/api/v1/menu"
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
        menuController := new(menu.MenuController)

        // 仅需登录，不校验 RBAC
        authGroup := v1.Group("/")
        authGroup.Use(middlewares.AuthJWT())
        {
            authGroup.GET("me", authController.Me)
        }

        // 需登录 + RBAC 校验
        rbacGroup := v1.Group("/")
        rbacGroup.Use(middlewares.AuthJWT(), middlewares.RBAC())
        {
            rbacGroup.POST("users/create", userController.Create)
            rbacGroup.POST("users/update", userController.Update)
            rbacGroup.POST("users/delete", userController.Delete)
            rbacGroup.POST("users/list", userController.List)

            rbacGroup.POST("roles/create", roleController.Create)
            rbacGroup.POST("roles/update", roleController.Update)
            rbacGroup.POST("roles/delete", roleController.Delete)
            rbacGroup.POST("roles/list", roleController.List)

            rbacGroup.POST("permissions/create", permissionController.Create)
            rbacGroup.POST("permissions/update", permissionController.Update)
            rbacGroup.POST("permissions/delete", permissionController.Delete)
            rbacGroup.POST("permissions/list", permissionController.List)

            rbacGroup.POST("menus/create", menuController.Create)
            rbacGroup.POST("menus/update", menuController.Update)
            rbacGroup.POST("menus/delete", menuController.Delete)
            rbacGroup.POST("menus/list", menuController.List)

            rbacGroup.POST("users/assign-role", userController.AssignRole)
            rbacGroup.POST("users/assign-permission", userController.AssignPermission)
            rbacGroup.POST("users/get-roles", userController.GetRolesForUser)
            rbacGroup.POST("users/get-permissions", userController.GetPermissionsForUser)
            rbacGroup.POST("roles/assign-permission", roleController.AssignPermission)
            rbacGroup.POST("roles/get-permissions", roleController.GetPermissionsForRole)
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