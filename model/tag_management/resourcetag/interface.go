package resourcetag

import "context"

// Model 资源标签关联仓储接口
// 支持GORM和SQLx双ORM实现，通过工厂模式自动选择
type Model interface {
	// Insert 建立资源与标签的关联
	// 如果关联已存在，返回错误或忽略（幂等性）
	Insert(ctx context.Context, data *ResourceTag) (*ResourceTag, error)

	// BatchInsert 批量建立关联
	// 使用事务保证原子性，部分失败时回滚所有操作
	BatchInsert(ctx context.Context, data []*ResourceTag) error

	// Delete 删除资源与标签的关联
	// 删除指定的资源-标签关联
	Delete(ctx context.Context, resourceId int64, tagId int64) error

	// BatchDelete 批量删除关联
	// 删除资源与多个标签的关联
	BatchDelete(ctx context.Context, resourceId int64, tagIds []int64) error

	// DeleteByResource 删除资源的所有标签关联
	// 删除指定资源的所有标签
	DeleteByResource(ctx context.Context, resourceId int64) error

	// DeleteByTag 删除标签的所有资源关联
	// 删除指定标签的所有资源关联
	DeleteByTag(ctx context.Context, tagId int64) error

	// FindByResource 查询资源的所有标签
	// 返回资源关联的所有标签列表
	FindByResource(ctx context.Context, resourceId int64) ([]*ResourceTag, error)

	// FindByTag 查询标签的所有资源
	// 支持分页，返回标签关联的资源列表和总数
	FindByTag(ctx context.Context, tagId int64, page, pageSize int) ([]*ResourceTag, int64, error)

	// FindByTagsAnd 根据多个标签查询资源（AND逻辑）
	// 返回同时关联所有指定标签的资源ID列表
	FindByTagsAnd(ctx context.Context, tagIds []int64, page, pageSize int) ([]int64, int64, error)

	// FindByTagsOr 根据多个标签查询资源（OR逻辑）
	// 返回关联任意一个指定标签的资源ID列表
	FindByTagsOr(ctx context.Context, tagIds []int64, page, pageSize int) ([]int64, int64, error)

	// CheckExists 检查关联是否存在
	// 返回true表示资源-标签关联已存在
	CheckExists(ctx context.Context, resourceId int64, tagId int64) (bool, error)

	// CountByTag 统计标签关联的资源数量
	// 返回指定标签关联的资源总数
	CountByTag(ctx context.Context, tagId int64) (int64, error)

	// WithTx 使用指定事务创建新的Model实例
	// 用于在事务中执行多个操作
	WithTx(tx interface{}) Model

	// Trans 在事务中执行函数
	// 自动管理事务的提交和回滚
	Trans(ctx context.Context, fn func(ctx context.Context, model Model) error) error
}

