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

type GetTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTagLogic {
	return &GetTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTagLogic) GetTag(req *types.GetTagReq) (resp *types.GetTagResp, err error) {
	// 1. 调用Model层查询标签
	tagData, err := l.svcCtx.TagModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == tag.ErrNotFound {
			return nil, fmt.Errorf("标签不存在")
		}
		l.Error("查询标签失败: %v", err)
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	// 2. 数据转换 (model.Tag → types.Resp)
	return &types.GetTagResp{
		Id:          tagData.Id,
		Name:        tagData.Name,
		Description: tagData.Description,
		Status:      tagData.Status,
		CreatedAt:   tagData.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   tagData.UpdatedAt.Format(time.RFC3339),
	}, nil
}
