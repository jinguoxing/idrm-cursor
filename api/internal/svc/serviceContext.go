// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"database/sql"
	"fmt"

	"idrm/api/internal/config"
	"idrm/model/tag_management/resourcetag"
	"idrm/model/tag_management/tag"
	"idrm/pkg/db"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config          config.Config
	TagModel        tag.Model
	ResourceTagModel resourcetag.Model
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库连接（使用ResourceCatalog数据库）
	// TODO: 根据实际配置选择数据库
	gormDB, err := initGormDB(c)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize database: %v", err))
	}

	// 获取底层sql.DB（用于SQLx降级）
	var sqlDB *sql.DB
	if gormDB != nil {
		sqlDB, _ = gormDB.DB()
	}

	// 使用工厂函数创建Model实例
	tagModel := tag.NewModel(sqlDB, gormDB)
	resourceTagModel := resourcetag.NewModel(sqlDB, gormDB)

	return &ServiceContext{
		Config:           c,
		TagModel:         tagModel,
		ResourceTagModel: resourceTagModel,
	}
}

// initGormDB 初始化GORM数据库连接
// 使用ResourceCatalog数据库配置
// 注意：实际使用时需要根据配置文件的数据库连接信息进行解析
func initGormDB(c config.Config) (*gorm.DB, error) {
	// TODO: 从配置文件读取数据库连接信息
	// 当前使用默认值，实际项目中需要：
	// 1. 在config.Config中添加数据库配置字段
	// 2. 从配置文件或环境变量读取连接信息
	dbConfig := db.Config{
		Host:            "127.0.0.1",
		Port:            3306,
		Database:        "idrm_resource_catalog",
		Username:        "root",
		Password:        "",
		Charset:         "utf8mb4",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: 3600,
		LogLevel:        "warn",
	}

	return db.InitGorm(dbConfig)
}
