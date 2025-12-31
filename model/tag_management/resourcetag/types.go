package resourcetag

import "time"

// ResourceTag 资源标签关联实体
type ResourceTag struct {
	Id          int64     `gorm:"primaryKey;column:id" json:"id"`
	ResourceId  int64     `gorm:"column:resource_id;type:bigint unsigned;not null;uniqueIndex:uk_resource_tag" json:"resourceId"`
	ResourceType string    `gorm:"column:resource_type;type:varchar(50);default:'data_resource';uniqueIndex:uk_resource_tag" json:"resourceType"`
	TagId       int64     `gorm:"column:tag_id;type:bigint unsigned;not null;index:idx_tag;uniqueIndex:uk_resource_tag" json:"tagId"`
	CreatorId   int64     `gorm:"column:creator_id;type:bigint unsigned" json:"creatorId"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime;index:idx_created_at" json:"createdAt"`
}

// TableName 指定表名
func (ResourceTag) TableName() string {
	return "resource_tags"
}

