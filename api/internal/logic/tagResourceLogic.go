// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"
	"idrm/model/tag_management/resourcetag"
	"idrm/model/tag_management/tag"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagResourceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagResourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagResourceLogic {
	return &TagResourceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TagResourceLogic) TagResource(req *types.TagResourceReq) (resp *types.TagResourceResp, err error) {
	// 1. 标签ID列表验证（1-50个标签）
	if len(req.TagIds) == 0 || len(req.TagIds) > 50 {
		return nil, fmt.Errorf("标签数量必须在1-50个之间")
	}

	// 2. 设置默认资源类型
	resourceType := req.ResourceType
	if resourceType == "" {
		resourceType = "data_resource"
	}

	// 3. 验证标签存在性并收集需要创建的关联
	var toCreate []*resourcetag.ResourceTag
	var failedTags []int64

	for _, tagId := range req.TagIds {
		// 检查标签是否存在
		_, err := l.svcCtx.TagModel.FindOne(l.ctx, tagId)
		if err != nil {
			if err == tag.ErrNotFound {
				failedTags = append(failedTags, tagId)
				continue
			}
			l.Error("查询标签失败: %v", err)
			return nil, fmt.Errorf("查询标签 %d 失败: %w", tagId, err)
		}

		// 检查关联是否已存在
		exists, err := l.svcCtx.ResourceTagModel.CheckExists(l.ctx, req.ResourceId, tagId)
		if err != nil {
			l.Error("检查关联是否存在失败: %v", err)
			return nil, fmt.Errorf("检查关联是否存在失败: %w", err)
		}

		// 如果不存在，添加到创建列表（幂等性：已存在的忽略）
		if !exists {
			toCreate = append(toCreate, &resourcetag.ResourceTag{
				ResourceId:   req.ResourceId,
				ResourceType: resourceType,
				TagId:        tagId,
				CreatedAt:    time.Now(),
			})
		}
	}

	// 4. 批量建立关联（使用事务）
	if len(toCreate) > 0 {
		err := l.svcCtx.ResourceTagModel.Trans(l.ctx, func(ctx context.Context, model resourcetag.Model) error {
			return model.BatchInsert(ctx, toCreate)
		})
		if err != nil {
			l.Error("批量创建资源标签关联失败: %v", err)
			return nil, fmt.Errorf("批量创建资源标签关联失败: %w", err)
		}
	}

	// 5. 记录日志
	l.Infow("资源打标签成功",
		logx.Field("resourceId", req.ResourceId),
		logx.Field("tagCount", len(req.TagIds)),
		logx.Field("successCount", len(req.TagIds)-len(failedTags)),
	)

	// 6. 返回结果
	return &types.TagResourceResp{
		SuccessCount: len(req.TagIds) - len(failedTags),
		FailedCount:  len(failedTags),
		FailedTags:   failedTags,
	}, nil
}
