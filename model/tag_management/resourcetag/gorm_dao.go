package resourcetag

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// ResourceTagDao GORM实现的资源标签关联仓储
type ResourceTagDao struct {
	db *gorm.DB
}

// NewResourceTagDao 创建ResourceTagDao实例
func NewResourceTagDao(db *gorm.DB) *ResourceTagDao {
	return &ResourceTagDao{db: db}
}

// Insert 建立资源与标签的关联
func (d *ResourceTagDao) Insert(ctx context.Context, data *ResourceTag) (*ResourceTag, error) {
	if err := d.db.WithContext(ctx).Create(data).Error; err != nil {
		return nil, fmt.Errorf("failed to insert resource tag: %w", err)
	}
	return data, nil
}

// BatchInsert 批量建立关联
func (d *ResourceTagDao) BatchInsert(ctx context.Context, data []*ResourceTag) error {
	if len(data) == 0 {
		return nil
	}
	if err := d.db.WithContext(ctx).CreateInBatches(data, 100).Error; err != nil {
		return fmt.Errorf("failed to batch insert resource tags: %w", err)
	}
	return nil
}

// Delete 删除资源与标签的关联
func (d *ResourceTagDao) Delete(ctx context.Context, resourceId int64, tagId int64) error {
	if err := d.db.WithContext(ctx).
		Where("resource_id = ? AND tag_id = ?", resourceId, tagId).
		Delete(&ResourceTag{}).Error; err != nil {
		return fmt.Errorf("failed to delete resource tag: %w", err)
	}
	return nil
}

// BatchDelete 批量删除关联
func (d *ResourceTagDao) BatchDelete(ctx context.Context, resourceId int64, tagIds []int64) error {
	if len(tagIds) == 0 {
		return nil
	}
	if err := d.db.WithContext(ctx).
		Where("resource_id = ? AND tag_id IN ?", resourceId, tagIds).
		Delete(&ResourceTag{}).Error; err != nil {
		return fmt.Errorf("failed to batch delete resource tags: %w", err)
	}
	return nil
}

// DeleteByResource 删除资源的所有标签关联
func (d *ResourceTagDao) DeleteByResource(ctx context.Context, resourceId int64) error {
	if err := d.db.WithContext(ctx).
		Where("resource_id = ?", resourceId).
		Delete(&ResourceTag{}).Error; err != nil {
		return fmt.Errorf("failed to delete resource tags by resource: %w", err)
	}
	return nil
}

// DeleteByTag 删除标签的所有资源关联
func (d *ResourceTagDao) DeleteByTag(ctx context.Context, tagId int64) error {
	if err := d.db.WithContext(ctx).
		Where("tag_id = ?", tagId).
		Delete(&ResourceTag{}).Error; err != nil {
		return fmt.Errorf("failed to delete resource tags by tag: %w", err)
	}
	return nil
}

// FindByResource 查询资源的所有标签
func (d *ResourceTagDao) FindByResource(ctx context.Context, resourceId int64) ([]*ResourceTag, error) {
	var resourceTags []*ResourceTag
	if err := d.db.WithContext(ctx).
		Where("resource_id = ?", resourceId).
		Order("created_at DESC").
		Find(&resourceTags).Error; err != nil {
		return nil, fmt.Errorf("failed to find resource tags by resource: %w", err)
	}
	return resourceTags, nil
}

// FindByTag 查询标签的所有资源
func (d *ResourceTagDao) FindByTag(ctx context.Context, tagId int64, page, pageSize int) ([]*ResourceTag, int64, error) {
	var resourceTags []*ResourceTag
	var total int64

	query := d.db.WithContext(ctx).Model(&ResourceTag{}).Where("tag_id = ?", tagId)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count resource tags by tag: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&resourceTags).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find resource tags by tag: %w", err)
	}

	return resourceTags, total, nil
}

// FindByTagsAnd 根据多个标签查询资源（AND逻辑）
func (d *ResourceTagDao) FindByTagsAnd(ctx context.Context, tagIds []int64, page, pageSize int) ([]int64, int64, error) {
	if len(tagIds) == 0 {
		return []int64{}, 0, nil
	}

	var resourceIds []int64
	var total int64

	// 使用子查询：找到同时关联所有标签的资源ID
	sql := `
		SELECT resource_id
		FROM resource_tags
		WHERE tag_id IN ?
		GROUP BY resource_id
		HAVING COUNT(DISTINCT tag_id) = ?
	`

	// 统计总数
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS t", sql)
	if err := d.db.WithContext(ctx).Raw(countSQL, tagIds, len(tagIds)).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count resources by tags (AND): %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	querySQL := sql + " ORDER BY resource_id LIMIT ? OFFSET ?"
	if err := d.db.WithContext(ctx).Raw(querySQL, tagIds, len(tagIds), pageSize, offset).Scan(&resourceIds).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find resources by tags (AND): %w", err)
	}

	return resourceIds, total, nil
}

// FindByTagsOr 根据多个标签查询资源（OR逻辑）
func (d *ResourceTagDao) FindByTagsOr(ctx context.Context, tagIds []int64, page, pageSize int) ([]int64, int64, error) {
	if len(tagIds) == 0 {
		return []int64{}, 0, nil
	}

	var resourceIds []int64
	var total int64

	query := d.db.WithContext(ctx).Model(&ResourceTag{}).
		Where("tag_id IN ?", tagIds).
		Distinct("resource_id")

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count resources by tags (OR): %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).
		Pluck("resource_id", &resourceIds).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find resources by tags (OR): %w", err)
	}

	return resourceIds, total, nil
}

// CheckExists 检查关联是否存在
func (d *ResourceTagDao) CheckExists(ctx context.Context, resourceId int64, tagId int64) (bool, error) {
	var count int64
	err := d.db.WithContext(ctx).
		Model(&ResourceTag{}).
		Where("resource_id = ? AND tag_id = ?", resourceId, tagId).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check if resource tag exists: %w", err)
	}

	return count > 0, nil
}

// CountByTag 统计标签关联的资源数量
func (d *ResourceTagDao) CountByTag(ctx context.Context, tagId int64) (int64, error) {
	var count int64
	if err := d.db.WithContext(ctx).
		Model(&ResourceTag{}).
		Where("tag_id = ?", tagId).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count resources by tag: %w", err)
	}
	return count, nil
}

// WithTx 使用指定事务创建新的Model实例
func (d *ResourceTagDao) WithTx(tx interface{}) Model {
	gormTx, ok := tx.(*gorm.DB)
	if !ok {
		return nil
	}
	return &ResourceTagDao{db: gormTx}
}

// Trans 在事务中执行函数
func (d *ResourceTagDao) Trans(ctx context.Context, fn func(ctx context.Context, model Model) error) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txModel := &ResourceTagDao{db: tx}
		return fn(ctx, txModel)
	})
}

