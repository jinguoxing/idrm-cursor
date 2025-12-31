// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"
	"idrm/model/tag_management/tag"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTagLogic {
	return &DeleteTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTagLogic) DeleteTag(req *types.DeleteTagReq) (resp *types.Response, err error) {
	// 1. 标签存在性检查
	tagData, err := l.svcCtx.TagModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == tag.ErrNotFound {
			return nil, fmt.Errorf("标签不存在")
		}
		l.Error("查询标签失败: %v", err)
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	// 2. 标签使用检查
	count, err := l.svcCtx.ResourceTagModel.CountByTag(l.ctx, req.Id)
	if err != nil {
		l.Error("统计标签使用情况失败: %v", err)
		return nil, fmt.Errorf("统计标签使用情况失败: %w", err)
	}

	if count > 0 {
		return nil, fmt.Errorf("标签正在使用中，无法删除（关联了 %d 个资源）", count)
	}

	// 3. 删除标签（软删除）
	if err := l.svcCtx.TagModel.Delete(l.ctx, req.Id); err != nil {
		l.Error("删除标签失败: %v", err)
		return nil, fmt.Errorf("删除标签失败: %w", err)
	}

	// 4. 记录日志
	l.Infow("标签删除成功",
		logx.Field("tagId", req.Id),
		logx.Field("tagName", tagData.Name),
	)

	return &types.Response{
		Code: 0,
		Msg:  "删除成功",
	}, nil
}
