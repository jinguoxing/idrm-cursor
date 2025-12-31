package resourcetag

import (
	"context"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB 创建测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}

	// 自动迁移（需要tags表和resource_tags表）
	// 注意：实际测试中需要先创建tags表
	err = db.AutoMigrate(&ResourceTag{})
	if err != nil {
		t.Fatalf("数据库迁移失败: %v", err)
	}

	return db
}

// TestResourceTagDao_Insert 测试Insert方法
func TestResourceTagDao_Insert(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		data    *ResourceTag
		wantErr bool
	}{
		{
			name: "正常创建关联",
			data: &ResourceTag{
				ResourceId:   1,
				ResourceType: "data_resource",
				TagId:        1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := dao.Insert(ctx, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Insert() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.Id == 0 {
					t.Error("Insert() 返回的关联ID为空")
				}
			}
		})
	}
}

// TestResourceTagDao_BatchInsert 测试BatchInsert方法
func TestResourceTagDao_BatchInsert(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		data    []*ResourceTag
		wantErr bool
	}{
		{
			name: "批量插入",
			data: []*ResourceTag{
				{ResourceId: 1, ResourceType: "data_resource", TagId: 1},
				{ResourceId: 1, ResourceType: "data_resource", TagId: 2},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := dao.BatchInsert(ctx, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("BatchInsert() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestResourceTagDao_FindByResource 测试FindByResource方法
func TestResourceTagDao_FindByResource(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	// 创建测试数据
	testData := []*ResourceTag{
		{ResourceId: 1, ResourceType: "data_resource", TagId: 1},
		{ResourceId: 1, ResourceType: "data_resource", TagId: 2},
	}
	for _, data := range testData {
		_, err := dao.Insert(ctx, data)
		if err != nil {
			t.Fatalf("创建测试数据失败: %v", err)
		}
	}

	// 查询资源的所有标签
	result, err := dao.FindByResource(ctx, 1)
	if err != nil {
		t.Errorf("FindByResource() error = %v", err)
		return
	}
	if len(result) != 2 {
		t.Errorf("FindByResource() 返回数量 = %v, want 2", len(result))
	}
}

// TestResourceTagDao_Delete 测试Delete方法
func TestResourceTagDao_Delete(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	// 创建测试数据
	data := &ResourceTag{
		ResourceId:   1,
		ResourceType: "data_resource",
		TagId:        1,
	}
	result, err := dao.Insert(ctx, data)
	if err != nil {
		t.Fatalf("创建测试数据失败: %v", err)
	}

	// 删除关联
	err = dao.Delete(ctx, 1, 1)
	if err != nil {
		t.Errorf("Delete() error = %v", err)
		return
	}

	// 验证删除（CheckExists应该返回false）
	exists, err := dao.CheckExists(ctx, 1, 1)
	if err != nil {
		t.Errorf("CheckExists() error = %v", err)
		return
	}
	if exists {
		t.Error("Delete() 删除后，CheckExists应该返回false")
	}
	_ = result // 避免未使用变量
}

// TestResourceTagDao_BatchDelete 测试BatchDelete方法
func TestResourceTagDao_BatchDelete(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	// 创建测试数据
	testData := []*ResourceTag{
		{ResourceId: 1, ResourceType: "data_resource", TagId: 1},
		{ResourceId: 1, ResourceType: "data_resource", TagId: 2},
		{ResourceId: 1, ResourceType: "data_resource", TagId: 3},
	}
	for _, data := range testData {
		_, err := dao.Insert(ctx, data)
		if err != nil {
			t.Fatalf("创建测试数据失败: %v", err)
		}
	}

	// 批量删除
	err := dao.BatchDelete(ctx, 1, []int64{1, 2})
	if err != nil {
		t.Errorf("BatchDelete() error = %v", err)
		return
	}

	// 验证删除
	result, err := dao.FindByResource(ctx, 1)
	if err != nil {
		t.Errorf("FindByResource() error = %v", err)
		return
	}
	if len(result) != 1 {
		t.Errorf("BatchDelete() 删除后应该还剩1条，但还有 %v 条", len(result))
	}
}

// TestResourceTagDao_CheckExists 测试CheckExists方法
func TestResourceTagDao_CheckExists(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	// 创建测试数据
	data := &ResourceTag{
		ResourceId:   1,
		ResourceType: "data_resource",
		TagId:        1,
	}
	_, err := dao.Insert(ctx, data)
	if err != nil {
		t.Fatalf("创建测试数据失败: %v", err)
	}

	tests := []struct {
		name       string
		resourceId int64
		tagId      int64
		want       bool
	}{
		{
			name:       "关联存在",
			resourceId: 1,
			tagId:      1,
			want:       true,
		},
		{
			name:       "关联不存在",
			resourceId: 1,
			tagId:      999,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists, err := dao.CheckExists(ctx, tt.resourceId, tt.tagId)
			if err != nil {
				t.Errorf("CheckExists() error = %v", err)
				return
			}
			if exists != tt.want {
				t.Errorf("CheckExists() = %v, want %v", exists, tt.want)
			}
		})
	}
}

// TestResourceTagDao_CountByTag 测试CountByTag方法
func TestResourceTagDao_CountByTag(t *testing.T) {
	db := setupTestDB(t)
	dao := NewResourceTagDao(db)
	ctx := context.Background()

	// 创建测试数据
	testData := []*ResourceTag{
		{ResourceId: 1, ResourceType: "data_resource", TagId: 1},
		{ResourceId: 2, ResourceType: "data_resource", TagId: 1},
		{ResourceId: 3, ResourceType: "data_resource", TagId: 1},
	}
	for _, data := range testData {
		_, err := dao.Insert(ctx, data)
		if err != nil {
			t.Fatalf("创建测试数据失败: %v", err)
		}
	}

	// 统计标签关联数量
	count, err := dao.CountByTag(ctx, 1)
	if err != nil {
		t.Errorf("CountByTag() error = %v", err)
		return
	}
	if count != 3 {
		t.Errorf("CountByTag() = %v, want 3", count)
	}
}

