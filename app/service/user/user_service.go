package user

import (
	"errors"
	"golang.org/x/exp/slices"

	permissionModel "github.com/Zero0719/go-admin-api/app/models/permission"
	roleModel "github.com/Zero0719/go-admin-api/app/models/role"
	userModel "github.com/Zero0719/go-admin-api/app/models/user"
	"github.com/Zero0719/go-admin-api/pkg/casbin"
	"github.com/spf13/cast"
)

/**
 * @description: 创建用户
 * @param {map[string]interface{}} data
 * @return {*userModel.User, error}
 */
func Create(data map[string]interface{}) (*userModel.User, error) {
	user := &userModel.User{}
	name, ok := data["name"].(string)
	if !ok {
		return nil, errors.New("用户名不能为空")
	}
	user.Name = name
	
	email, ok := data["email"].(string)
	if !ok {
		return nil, errors.New("邮箱不能为空")
	}
	user.Email = email
	
	password, ok := data["password"].(string)
	if !ok {
		return nil, errors.New("密码不能为空")
	}
	user.Password = password
	
	if userModel.GetByName(name).ID > 0 {
		return nil, errors.New("用户名已存在")
	}

	if phone, ok := data["phone"].(string); ok {
		user.Phone = phone
	}

	return user.Create()
}

/**
 * @description: 更新用户
 * @param {map[string]interface{}} data
 * @return {*userModel.User, error}
 */
func Update(data map[string]interface{}) (*userModel.User, error) {
	id, ok := data["id"].(uint64)
	if !ok {
		return nil, errors.New("ID不能为空")
	}

	user, err := userModel.Get(id)
	if err != nil {
		return nil, err
	}
	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	updateData := make(map[string]interface{})
	if email, ok := data["email"].(string); ok {
		updateData["email"] = email
	}
	if phone, ok := data["phone"].(string); ok {
		updateData["phone"] = phone
	}

	return user.Update(updateData)
}

func Delete(id uint64) error {
	user, err := userModel.Get(id)
	if err != nil {
		return errors.New("获取用户失败")
	}
	if user.ID == 0 {
		return errors.New("用户不存在")
	}

	return user.Delete()
}

func GetList(params map[string]interface{}) (users []userModel.User, total int64, err error) {
	return userModel.GetList(params)
}

func AssignRole(userID uint64, roleIDs []uint64) (bool, error) {
	user, err := userModel.Get(userID)
	if err != nil {
		return false, err
	}

	if (len(roleIDs) == 0) {
		return casbin.DeleteRolesForUser(cast.ToString(user.ID))
	}

	roles, err := roleModel.GetByIDs(roleIDs)
	if err != nil {
		return false, err
	}

	if len(roles) != len(roleIDs) {
		return false, errors.New("部分角色不存在，请检查角色ID")
	}

	// 先移除该用户的所有角色
	_, err = casbin.DeleteRolesForUser(cast.ToString(user.ID))
	if err != nil {
		return false, err
	}

	roleFlags := make([]string, 0, len(roles))
	for _, role := range roles {
		roleFlags = append(roleFlags, role.Flag)
	}

	return casbin.AddRolesForUser(cast.ToString(user.ID), roleFlags)
}

func AssignPermission(userID uint64, permissionIDs []uint64) (bool, error) {
	user, err := userModel.Get(userID)
	if err != nil {
		return false, err
	}

	if (len(permissionIDs) == 0) {
		return casbin.DeletePermissionsForUser(cast.ToString(user.ID))
	}

	permissions, err := permissionModel.GetByIDs(permissionIDs)
	if err != nil {
		return false, err
	}

	if len(permissions) != len(permissionIDs) {
		return false, errors.New("部分权限不存在，请检查权限ID")
	}

	permissionFlags := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		permissionFlags = append(permissionFlags, permission.Flag)
	}

	return casbin.AddPermissionsForUser(cast.ToString(user.ID), permissionFlags)
}

func GetRolesForUser(userID uint64) ([]roleModel.Role, error) {
	rolesFlag, _ := casbin.GetRolesForUser(cast.ToString(userID))
	
	roles, err := roleModel.GetByFlags(rolesFlag)
	if err != nil {
		return nil, err
	}

	return roles, nil
}

func GetPermissionsForUser(userID uint64) ([]permissionModel.Permission, error) {
	permissionsFlag := make([]string, 0)
	tempPermissions, err := casbin.GetPermissionsForUser(cast.ToString(userID))
	if err != nil {
		return nil, err
	}
	for _, permission := range tempPermissions {
		permissionsFlag = append(permissionsFlag, permission[1])
	}
	permissions, err := permissionModel.GetByFlags(permissionsFlag)
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

func HasPermission(userID uint64, method string, uri string) (bool, error) {
	// 用户 ID 为 1 或拥有 admin 角色时直接放行，不依赖 Casbin 模型
	if userID == 1 {
		return true, nil
	}
	roles, err := casbin.GetRolesForUser(cast.ToString(userID))
	if err != nil {
		return false, err
	}
	if slices.Contains(roles, "admin") {
		return true, nil
	}
	return casbin.HasPermissionForUser(cast.ToString(userID), method, uri)
}
