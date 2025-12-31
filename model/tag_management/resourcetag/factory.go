package resourcetag

import (
	"database/sql"
	"sync"

	"gorm.io/gorm"
)

var (
	gormFactory func(*gorm.DB) Model
	sqlxFactory func(*sql.DB) Model
	mu          sync.RWMutex
)

// RegisterGormFactory 注册GORM工厂函数
func RegisterGormFactory(fn func(*gorm.DB) Model) {
	mu.Lock()
	defer mu.Unlock()
	gormFactory = fn
}

// RegisterSqlxFactory 注册SQLx工厂函数
func RegisterSqlxFactory(fn func(*sql.DB) Model) {
	mu.Lock()
	defer mu.Unlock()
	sqlxFactory = fn
}

// NewModel 创建Model实例
// 优先使用GORM，如果GORM不可用则降级到SQLx
func NewModel(sqlConn *sql.DB, gormDB *gorm.DB) Model {
	mu.RLock()
	defer mu.RUnlock()

	// 优先使用GORM
	if gormDB != nil && gormFactory != nil {
		return gormFactory(gormDB)
	}

	// 降级到SQLx
	if sqlConn != nil && sqlxFactory != nil {
		return sqlxFactory(sqlConn)
	}

	panic("no database connection available")
}

// init 注册GORM工厂函数
func init() {
	RegisterGormFactory(func(db *gorm.DB) Model {
		return NewResourceTagDao(db)
	})
	// SQLx工厂函数待实现
	// RegisterSqlxFactory(func(db *sql.DB) Model { ... })
}
