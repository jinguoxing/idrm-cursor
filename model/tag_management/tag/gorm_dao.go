package tag

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// TagDao GORM实现的标签仓储
type TagDao struct {
	db *gorm.DB
}

// NewTagDao 创建TagDao实例
func NewTagDao(db *gorm.DB) *TagDao {
	return &TagDao{db: db}
}

// Insert 插入新标签
func (d *TagDao) Insert(ctx context.Context, data *Tag) (*Tag, error) {
	if err := d.db.WithContext(ctx).Create(data).Error; err != nil {
		return nil, fmt.Errorf("failed to insert tag: %w", err)
	}
	return data, nil
}

// FindOne 根据ID查询标签
func (d *TagDao) FindOne(ctx context.Context, id int64) (*Tag, error) {
	var tag Tag
	err := d.db.WithContext(ctx).
		Where("id = ?", id).
		First(&tag).Error

	if err == gorm.ErrRecordNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find tag by id %d: %w", id, err)
	}
	return &tag, nil
}

// FindByName 根据名称查询标签
func (d *TagDao) FindByName(ctx context.Context, name string) (*Tag, error) {
	var tag Tag
	err := d.db.WithContext(ctx).
		Where("name = ?", name).
		First(&tag).Error

	if err == gorm.ErrRecordNotFound {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find tag by name %s: %w", name, err)
	}
	return &tag, nil
}

// Update 更新标签
func (d *TagDao) Update(ctx context.Context, data *Tag) error {
	if err := d.db.WithContext(ctx).Model(data).Updates(data).Error; err != nil {
		return fmt.Errorf("failed to update tag %d: %w", data.Id, err)
	}
	return nil
}

// Delete 删除标签（软删除）
func (d *TagDao) Delete(ctx context.Context, id int64) error {
	if err := d.db.WithContext(ctx).Delete(&Tag{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete tag %d: %w", id, err)
	}
	return nil
}

// List 分页查询标签列表
func (d *TagDao) List(ctx context.Context, page, pageSize int, keyword string) ([]*Tag, int64, error) {
	var tags []*Tag
	var total int64

	query := d.db.WithContext(ctx).Model(&Tag{})

	// 关键词搜索
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tags: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&tags).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list tags: %w", err)
	}

	return tags, total, nil
}

// CountByResourceCount 统计标签使用情况
func (d *TagDao) CountByResourceCount(ctx context.Context) ([]*TagStats, error) {
	var stats []*TagStats

	// 使用LEFT JOIN查询标签及其关联的资源数量
	sql := `
		SELECT 
			t.id AS tag_id,
			t.name AS tag_name,
			COUNT(rt.id) AS resource_count,
			t.created_at AS created_at,
			MAX(rt.created_at) AS last_used_at
		FROM tags t
		LEFT JOIN resource_tags rt ON t.id = rt.tag_id
		WHERE t.deleted_at IS NULL
		GROUP BY t.id, t.name, t.created_at
		ORDER BY resource_count DESC, t.created_at DESC
	`

	if err := d.db.WithContext(ctx).Raw(sql).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("failed to count tags by resource count: %w", err)
	}

	return stats, nil
}

// CheckInUse 检查标签是否被使用
func (d *TagDao) CheckInUse(ctx context.Context, tagId int64) (bool, error) {
	var count int64
	err := d.db.WithContext(ctx).
		Table("resource_tags").
		Where("tag_id = ?", tagId).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check if tag %d is in use: %w", tagId, err)
	}

	return count > 0, nil
}

// WithTx 使用指定事务创建新的Model实例
func (d *TagDao) WithTx(tx interface{}) Model {
	gormTx, ok := tx.(*gorm.DB)
	if !ok {
		return nil
	}
	return &TagDao{db: gormTx}
}

// Trans 在事务中执行函数
func (d *TagDao) Trans(ctx context.Context, fn func(ctx context.Context, model Model) error) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txModel := &TagDao{db: tx}
		return fn(ctx, txModel)
	})
}

