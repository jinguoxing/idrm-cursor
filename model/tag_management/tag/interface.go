package tag

import "context"

// Model 标签仓储接口
// 支持GORM和SQLx双ORM实现，通过工厂模式自动选择
type Model interface {
	// Insert 插入新标签
	// 参数data中的Id会被自动生成
	// 返回插入后的完整记录（包含Id和时间戳）
	Insert(ctx context.Context, data *Tag) (*Tag, error)

	// FindOne 根据ID查询标签
	// 如果标签不存在或已被软删除，返回ErrNotFound
	FindOne(ctx context.Context, id int64) (*Tag, error)

	// FindByName 根据名称查询标签（用于唯一性检查）
	// 如果标签不存在或已被软删除，返回ErrNotFound
	FindByName(ctx context.Context, name string) (*Tag, error)

	// Update 更新标签
	// 只更新非零值字段
	Update(ctx context.Context, data *Tag) error

	// Delete 删除标签（软删除）
	// 设置deleted_at字段，不物理删除记录
	Delete(ctx context.Context, id int64) error

	// List 分页查询标签列表
	// page: 页码，从1开始
	// pageSize: 每页数量
	// keyword: 关键词搜索（可选，搜索name和description）
	// 返回标签列表和总数
	List(ctx context.Context, page, pageSize int, keyword string) ([]*Tag, int64, error)

	// CountByResourceCount 统计标签使用情况（关联资源数量）
	// 返回所有标签及其关联的资源数量统计
	CountByResourceCount(ctx context.Context) ([]*TagStats, error)

	// CheckInUse 检查标签是否被使用
	// 通过查询resource_tags表判断标签是否有关联的资源
	// 返回true表示标签正在使用中
	CheckInUse(ctx context.Context, tagId int64) (bool, error)

	// WithTx 使用指定事务创建新的Model实例
	// 用于在事务中执行多个操作
	WithTx(tx interface{}) Model

	// Trans 在事务中执行函数
	// 自动管理事务的提交和回滚
	Trans(ctx context.Context, fn func(ctx context.Context, model Model) error) error
}
