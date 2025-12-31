// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"
	"idrm/model/tag_management/tag"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetResourceTagsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetResourceTagsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetResourceTagsLogic {
	return &GetResourceTagsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetResourceTagsLogic) GetResourceTags(req *types.GetResourceTagsReq) (resp *types.GetResourceTagsResp, err error) {
	// 1. 调用ResourceTagModel查询资源的所有标签
	resourceTags, err := l.svcCtx.ResourceTagModel.FindByResource(l.ctx, req.ResourceId)
	if err != nil {
		l.Error("查询资源的标签失败: %v", err)
		return nil, fmt.Errorf("查询资源的标签失败: %w", err)
	}

	// 2. 获取标签详情并转换
	tagItems := make([]types.TagItem, 0, len(resourceTags))
	for _, rt := range resourceTags {
		// 查询标签详情
		tagData, err := l.svcCtx.TagModel.FindOne(l.ctx, rt.TagId)
		if err != nil {
			// 如果标签不存在（可能被删除），跳过
			if err == tag.ErrNotFound {
				continue
			}
			l.Slow("查询标签详情失败: %v", err)
			continue
		}

		tagItems = append(tagItems, types.TagItem{
			Id:          tagData.Id,
			Name:        tagData.Name,
			Description: tagData.Description,
			Status:      tagData.Status,
			CreatedAt:   tagData.CreatedAt.Format(time.RFC3339),
		})
	}

	return &types.GetResourceTagsResp{
		Tags: tagItems,
	}, nil
}
