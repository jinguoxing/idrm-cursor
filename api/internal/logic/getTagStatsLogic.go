// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"sort"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTagStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTagStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTagStatsLogic {
	return &GetTagStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTagStatsLogic) GetTagStats() (resp *types.GetTagStatsResp, err error) {
	// 1. 调用Model层获取统计信息
	stats, err := l.svcCtx.TagModel.CountByResourceCount(l.ctx)
	if err != nil {
		l.Error("获取标签统计失败: %v", err)
		return nil, fmt.Errorf("获取标签统计失败: %w", err)
	}

	// 2. 数据转换 (model.TagStats[] → types.Resp)
	statsItems := make([]types.TagStatsItem, 0, len(stats))
	for _, s := range stats {
		statsItems = append(statsItems, types.TagStatsItem{
			TagId:         s.TagId,
			TagName:       s.TagName,
			ResourceCount: s.ResourceCount,
			CreatedAt:     s.CreatedAt.Format(time.RFC3339),
			LastUsedAt:    s.LastUsedAt.Format(time.RFC3339),
		})
	}

	// 3. 排序（按使用频率降序，然后按创建时间降序）
	sort.Slice(statsItems, func(i, j int) bool {
		if statsItems[i].ResourceCount != statsItems[j].ResourceCount {
			return statsItems[i].ResourceCount > statsItems[j].ResourceCount
		}
		return statsItems[i].CreatedAt > statsItems[j].CreatedAt
	})

	return &types.GetTagStatsResp{
		List: statsItems,
	}, nil
}
