// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTagLogic {
	return &ListTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTagLogic) ListTag(req *types.ListTagReq) (resp *types.ListTagResp, err error) {
	// 1. 分页参数验证
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20 // 默认20，最大100
	}

	// 2. 调用Model层查询标签列表
	tags, total, err := l.svcCtx.TagModel.List(l.ctx, req.Page, req.PageSize, req.Keyword)
	if err != nil {
		l.Error("查询标签列表失败: %v", err)
		return nil, fmt.Errorf("查询标签列表失败: %w", err)
	}

	// 3. 数据转换 (model.Tag[] → types.Resp)
	tagItems := make([]types.TagItem, 0, len(tags))
	for _, t := range tags {
		tagItems = append(tagItems, types.TagItem{
			Id:          t.Id,
			Name:        t.Name,
			Description: t.Description,
			Status:      t.Status,
			CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		})
	}

	return &types.ListTagResp{
		List:     tagItems,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}
