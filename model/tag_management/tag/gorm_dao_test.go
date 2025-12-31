package tag

import (
	"context"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB 创建测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}

	// 自动迁移
	err = db.AutoMigrate(&Tag{})
	if err != nil {
		t.Fatalf("数据库迁移失败: %v", err)
	}

	return db
}

// TestTagDao_Insert 测试Insert方法
func TestTagDao_Insert(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		tag     *Tag
		wantErr bool
	}{
		{
			name: "正常创建标签",
			tag: &Tag{
				Name:        "测试标签",
				Description: "这是一个测试标签",
				Status:      1,
			},
			wantErr: false,
		},
		{
			name: "创建标签（无描述）",
			tag: &Tag{
				Name:   "标签2",
				Status: 1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := dao.Insert(ctx, tt.tag)
			if (err != nil) != tt.wantErr {
				t.Errorf("Insert() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.Id == 0 {
					t.Error("Insert() 返回的标签ID为空")
				}
				if result.CreatedAt.IsZero() {
					t.Error("Insert() 返回的创建时间为空")
				}
			}
		})
	}
}

// TestTagDao_Insert_DuplicateName 测试重复名称
func TestTagDao_Insert_DuplicateName(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 先创建一个标签
	tag1 := &Tag{Name: "测试标签", Status: 1}
	_, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建第一个标签失败: %v", err)
	}

	// 尝试创建同名标签
	tag2 := &Tag{Name: "测试标签", Status: 1}
	_, err = dao.Insert(ctx, tag2)
	if err == nil {
		t.Error("Insert() 应该返回重复名称错误")
	}
}

// TestTagDao_FindOne 测试FindOne方法
func TestTagDao_FindOne(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建一个标签
	tag1 := &Tag{Name: "测试标签", Status: 1}
	result, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建标签失败: %v", err)
	}

	tests := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{
			name:    "查询存在的标签",
			id:      result.Id,
			wantErr: false,
		},
		{
			name:    "查询不存在的标签",
			id:      99999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := dao.FindOne(ctx, tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("FindOne() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result == nil {
				t.Error("FindOne() 返回结果为空")
			}
			if !tt.wantErr && result.Id != tt.id {
				t.Errorf("FindOne() 返回的ID = %v, want %v", result.Id, tt.id)
			}
		})
	}
}

// TestTagDao_FindByName 测试FindByName方法
func TestTagDao_FindByName(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建一个标签
	tag1 := &Tag{Name: "测试标签", Status: 1}
	_, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建标签失败: %v", err)
	}

	tests := []struct {
		name    string
		tagName string
		wantErr bool
	}{
		{
			name:    "查询存在的标签名称",
			tagName: "测试标签",
			wantErr: false,
		},
		{
			name:    "查询不存在的标签名称",
			tagName: "不存在的标签",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := dao.FindByName(ctx, tt.tagName)
			if (err != nil) != tt.wantErr {
				t.Errorf("FindByName() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result == nil {
				t.Error("FindByName() 返回结果为空")
			}
			if !tt.wantErr && result.Name != tt.tagName {
				t.Errorf("FindByName() 返回的名称 = %v, want %v", result.Name, tt.tagName)
			}
		})
	}
}

// TestTagDao_Delete 测试Delete方法（软删除）
func TestTagDao_Delete(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建一个标签
	tag1 := &Tag{Name: "测试标签", Status: 1}
	result, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建标签失败: %v", err)
	}

	// 删除标签
	err = dao.Delete(ctx, result.Id)
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	// 验证标签已被软删除（FindOne应该返回ErrNotFound）
	_, err = dao.FindOne(ctx, result.Id)
	if err != ErrNotFound {
		t.Errorf("Delete() 软删除后，FindOne应该返回ErrNotFound，但返回 %v", err)
	}
}

// TestTagDao_List 测试List方法
func TestTagDao_List(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建多个标签
	tags := []*Tag{
		{Name: "标签1", Status: 1},
		{Name: "标签2", Status: 1},
		{Name: "测试标签", Status: 1},
	}
	for _, tag := range tags {
		_, err := dao.Insert(ctx, tag)
		if err != nil {
			t.Fatalf("创建标签失败: %v", err)
		}
	}

	tests := []struct {
		name     string
		page     int
		pageSize int
		keyword  string
		wantLen  int
	}{
		{
			name:     "分页查询（第1页，每页2条）",
			page:     1,
			pageSize: 2,
			keyword:  "",
			wantLen:  2,
		},
		{
			name:     "关键词搜索",
			page:     1,
			pageSize: 10,
			keyword:  "测试",
			wantLen:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, total, err := dao.List(ctx, tt.page, tt.pageSize, tt.keyword)
			if err != nil {
				t.Errorf("List() error = %v", err)
				return
			}
			if len(list) != tt.wantLen {
				t.Errorf("List() 返回列表长度 = %v, want %v", len(list), tt.wantLen)
			}
			if total < int64(tt.wantLen) {
				t.Errorf("List() 返回总数 = %v, want >= %v", total, tt.wantLen)
			}
		})
	}
}

// TestTagDao_Update 测试Update方法
func TestTagDao_Update(t *testing.T) {
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建一个标签
	tag1 := &Tag{Name: "测试标签", Description: "原始描述", Status: 1}
	result, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建标签失败: %v", err)
	}

	// 更新标签
	result.Description = "更新后的描述"
	err = dao.Update(ctx, result)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	// 验证更新
	updated, err := dao.FindOne(ctx, result.Id)
	if err != nil {
		t.Fatalf("查询更新后的标签失败: %v", err)
	}
	if updated.Description != "更新后的描述" {
		t.Errorf("Update() 更新失败，描述 = %v, want 更新后的描述", updated.Description)
	}
}

// TestTagDao_CheckInUse 测试CheckInUse方法
func TestTagDao_CheckInUse(t *testing.T) {
	// 注意：这个测试需要ResourceTag表，这里只做基本测试
	db := setupTestDB(t)
	dao := NewTagDao(db)
	ctx := context.Background()

	// 创建一个标签
	tag1 := &Tag{Name: "测试标签", Status: 1}
	result, err := dao.Insert(ctx, tag1)
	if err != nil {
		t.Fatalf("创建标签失败: %v", err)
	}

	// 检查是否被使用（在没有ResourceTag的情况下应该返回false）
	inUse, err := dao.CheckInUse(ctx, result.Id)
	if err != nil {
		t.Errorf("CheckInUse() error = %v", err)
	}
	if inUse {
		t.Error("CheckInUse() 应该返回false（标签未被使用）")
	}
}

