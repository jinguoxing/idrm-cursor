-- 资源标签关联表迁移脚本
-- 功能：数据标签管理 - 资源与标签的多对多关联表
-- 创建时间：2025-12-30
-- 说明：支持资源打标签、取消标签、按标签查询资源
-- 依赖：需要先创建tags表

CREATE TABLE IF NOT EXISTS `resource_tags` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '关联ID',
    `resource_id` bigint unsigned NOT NULL COMMENT '资源ID',
    `resource_type` varchar(50) NOT NULL DEFAULT 'data_resource' COMMENT '资源类型',
    `tag_id` bigint unsigned NOT NULL COMMENT '标签ID',
    `creator_id` bigint unsigned DEFAULT NULL COMMENT '创建者ID',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_resource_tag` (`resource_id`, `resource_type`, `tag_id`),
    KEY `idx_resource` (`resource_id`, `resource_type`),
    KEY `idx_tag` (`tag_id`),
    KEY `idx_created_at` (`created_at`),
    CONSTRAINT `fk_resource_tags_tag` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='资源标签关联表';

