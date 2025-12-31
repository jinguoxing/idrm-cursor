// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UntagResourceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUntagResourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UntagResourceLogic {
	return &UntagResourceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UntagResourceLogic) UntagResource(req *types.UntagResourceReq) (resp *types.Response, err error) {
	// 1. 标签ID列表验证
	if len(req.TagIds) == 0 {
		return nil, fmt.Errorf("标签ID列表不能为空")
	}

	// 2. 批量删除关联（幂等性：不存在的关联会被忽略）
	if err := l.svcCtx.ResourceTagModel.BatchDelete(l.ctx, req.ResourceId, req.TagIds); err != nil {
		l.Error("批量删除资源标签关联失败: %v", err)
		return nil, fmt.Errorf("批量删除资源标签关联失败: %w", err)
	}

	// 3. 记录日志
	l.Infow("资源取消标签成功",
		logx.Field("resourceId", req.ResourceId),
		logx.Field("tagCount", len(req.TagIds)),
	)

	return &types.Response{
		Code: 0,
		Msg:  "取消标签成功",
	}, nil
}
