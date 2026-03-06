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

// HasPermissionForUser 判断用户是否拥有某权限。request 为 (sub, obj, act)，matcher 用 r.act + ":" + r.obj 与 p.obj_act 比较，故传 (userID, uri, method)。
func HasPermissionForUser(userID string, method string, uri string) (bool, error) {
	return Enforcer.Enforce(userID, uri, method)
}

func AddRolesForUser(userID string, roles []string) (bool, error) {
	return Enforcer.AddRolesForUser(userID, roles)
}

func GetRolesForUser(userID string) ([]string, error) {
	return Enforcer.GetRolesForUser(userID)
}

func DeleteRolesForUser(userID string) (bool, error) {
	return Enforcer.DeleteRolesForUser(userID)
}

func AddPermissionsForUser(userID string, permissionFlags []string) (bool, error) {
	return Enforcer.AddPermissionsForUser(userID, permissionFlags)
}

func DeletePermissionsForUser(userID string) (bool, error) {
	return Enforcer.DeletePermissionsForUser(userID)
}

func GetPermissionsForUser(userID string) ([][]string, error) {
	return Enforcer.GetPermissionsForUser(userID)
}

func GetImplicitPermissionsForUser(userID string) ([][]string, error) {
	return Enforcer.GetImplicitPermissionsForUser(userID)
}