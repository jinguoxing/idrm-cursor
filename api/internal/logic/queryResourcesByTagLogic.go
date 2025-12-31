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

type QueryResourcesByTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryResourcesByTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryResourcesByTagLogic {
	return &QueryResourcesByTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryResourcesByTagLogic) QueryResourcesByTag(req *types.QueryResourcesByTagReq) (resp *types.QueryResourcesByTagResp, err error) {
	// 1. 标签ID列表验证
	if len(req.TagIds) == 0 {
		return nil, fmt.Errorf("标签ID列表不能为空")
	}

	// 2. 逻辑类型验证（AND/OR）
	if req.Logic != "AND" && req.Logic != "OR" {
		req.Logic = "AND" // 默认AND
	}

	// 3. 分页参数处理
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20 // 默认20，最大100
	}

	// 4. 根据逻辑类型调用不同方法
	var resourceIds []int64
	var total int64

	if req.Logic == "AND" {
		// AND逻辑：返回同时关联所有标签的资源
		resourceIds, total, err = l.svcCtx.ResourceTagModel.FindByTagsAnd(l.ctx, req.TagIds, req.Page, req.PageSize)
	} else {
		// OR逻辑：返回关联任意一个标签的资源
		resourceIds, total, err = l.svcCtx.ResourceTagModel.FindByTagsOr(l.ctx, req.TagIds, req.Page, req.PageSize)
	}

	if err != nil {
		l.Error("按标签查询资源失败: %v", err)
		return nil, fmt.Errorf("按标签查询资源失败: %w", err)
	}

	// 5. 返回结果
	return &types.QueryResourcesByTagResp{
		ResourceIds: resourceIds,
		Total:       total,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}, nil
}
