package tag

import (
	"time"

	"gorm.io/gorm"
)

// Tag 标签实体
type Tag struct {
	Id          int64          `gorm:"primaryKey;column:id" json:"id"`
	Name        string         `gorm:"column:name;type:varchar(50);uniqueIndex:uk_name;not null" json:"name"`
	Description string         `gorm:"column:description;type:varchar(200)" json:"description"`
	Status      int8           `gorm:"column:status;type:tinyint;default:1;index:idx_status" json:"status"`
	CreatorId   int64          `gorm:"column:creator_id;type:bigint unsigned" json:"creatorId"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:datetime;index:idx_created_at" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:datetime" json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;index" json:"-"`
}

// TableName 指定表名
func (Tag) TableName() string {
	return "tags"
}

// TagStats 标签统计信息
// 用于统计标签的使用情况
type TagStats struct {
	TagId         int64     `json:"tagId"`         // 标签ID
	TagName       string    `json:"tagName"`       // 标签名称
	ResourceCount int64     `json:"resourceCount"` // 关联的资源数量
	CreatedAt     time.Time `json:"createdAt"`     // 标签创建时间
	LastUsedAt    time.Time `json:"lastUsedAt"`    // 最后使用时间（最后关联时间）
}
