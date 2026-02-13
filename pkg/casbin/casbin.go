package casbin

import (
	"fmt"

	"github.com/Zero0719/go-admin-api/pkg/database"
	"github.com/Zero0719/go-admin-api/pkg/logger"
	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"go.uber.org/zap"
)

var (
	// Enforcer 是全局的 Casbin 执行器实例
	Enforcer *casbin.Enforcer
	// modelPath Casbin 模型文件路径
	modelPath = "config/rbac.model.conf"
)

// Init 初始化 Casbin Enforcer
func Init() error {
	return InitWithModelPath(modelPath)
}

// InitWithModelPath 使用指定的模型文件路径初始化 Casbin Enforcer
func InitWithModelPath(path string) error {
	casbinModel, err := model.NewModelFromFile(path)
	if err != nil {
		logger.Error("Failed to load casbin model", zap.String("path", path), zap.Error(err))
		return fmt.Errorf("failed to load casbin model: %w", err)
	}

	// 检查数据库是否已初始化
	if database.SqlDB == nil {
		return fmt.Errorf("database is not initialized, please call SetupDB() first")
	}

	// 使用已初始化的数据库连接创建适配器
	// gorm-adapter/v3 支持使用 *gorm.DB 或 *sql.DB
	adapter, err := gormadapter.NewAdapterByDB(database.DB)
	if err != nil {
		logger.Error("Failed to create casbin adapter", zap.Error(err))
		return fmt.Errorf("failed to create casbin adapter: %w", err)
	}

	Enforcer, err = casbin.NewEnforcer(casbinModel, adapter)
	if err != nil {
		logger.Error("Failed to create casbin enforcer", zap.Error(err))
		return fmt.Errorf("failed to create casbin enforcer: %w", err)
	}

	// 启用自动保存策略
	Enforcer.EnableAutoSave(true)

	// 加载策略
	if err = Enforcer.LoadPolicy(); err != nil {
		logger.Error("Failed to load casbin policy", zap.Error(err))
		return fmt.Errorf("failed to load casbin policy: %w", err)
	}

	logger.Info("Casbin enforcer initialized successfully")
	return nil
}

// ReloadPolicy 重新加载策略
func ReloadPolicy() error {
	if Enforcer == nil {
		return fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.LoadPolicy()
}

// SavePolicy 保存策略到数据库
func SavePolicy() error {
	if Enforcer == nil {
		return fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.SavePolicy()
}

// Enforce 检查权限
// sub: 主体（通常是用户ID或角色名）
// obj: 对象（通常是资源路径）
// act: 操作（通常是HTTP方法或操作名）
func Enforce(sub, obj, act string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.Enforce(sub, obj, act)
}

// AddPolicy 添加策略
func AddPolicy(sub, obj, act string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.AddPolicy(sub, obj, act)
}

// RemovePolicy 删除策略
func RemovePolicy(sub, obj, act string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.RemovePolicy(sub, obj, act)
}

// AddRoleForUser 为用户添加角色
func AddRoleForUser(user, role string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.AddGroupingPolicy(user, role)
}

// RemoveRoleForUser 移除用户的角色
func RemoveRoleForUser(user, role string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.RemoveGroupingPolicy(user, role)
}

// GetRolesForUser 获取用户的所有角色
func GetRolesForUser(user string) ([]string, error) {
	if Enforcer == nil {
		return nil, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.GetRolesForUser(user)
}

// GetUsersForRole 获取角色的所有用户
func GetUsersForRole(role string) ([]string, error) {
	if Enforcer == nil {
		return nil, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.GetUsersForRole(role)
}

// GetPermissionsForUser 获取用户的所有权限
func GetPermissionsForUser(user string) ([][]string, error) {
	if Enforcer == nil {
		return nil, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.GetPermissionsForUser(user)
}

// HasPermissionForUser 检查用户是否有指定权限
func HasPermissionForUser(user, obj, act string) (bool, error) {
	if Enforcer == nil {
		return false, fmt.Errorf("enforcer is not initialized")
	}
	return Enforcer.HasPermissionForUser(user, obj, act)
}
