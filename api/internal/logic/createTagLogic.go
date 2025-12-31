// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"
	"idrm/model/tag_management/tag"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTagLogic {
	return &CreateTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTagLogic) CreateTag(req *types.CreateTagReq) (resp *types.CreateTagResp, err error) {
	// 1. 业务验证
	if err := l.validateTag(req); err != nil {
		return nil, err
	}

	// 2. 检查标签名称唯一性
	existing, err := l.svcCtx.TagModel.FindByName(l.ctx, req.Name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("标签名称 %s 已存在", req.Name)
	}
	if err != nil && err != tag.ErrNotFound {
		l.Error("查询标签失败: ", err)
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	// 3. 数据转换 (types.Req → model.Tag)
	tagData := &tag.Tag{
		Name:        req.Name,
		Description: req.Description,
		Status:      1, // 默认启用
	}
	if req.Status != 0 {
		tagData.Status = req.Status
	}

	// 4. 调用Model层创建标签
	result, err := l.svcCtx.TagModel.Insert(l.ctx, tagData)
	if err != nil {
		l.Error("创建标签失败: ", err)
		return nil, fmt.Errorf("创建标签失败: %w", err)
	}

	// 5. 记录日志
	l.Infow("标签创建成功",
		logx.Field("tagId", result.Id),
		logx.Field("tagName", result.Name),
	)

	// 6. 数据转换 (model.Tag → types.Resp)
	return &types.CreateTagResp{
		Id:          result.Id,
		Name:        result.Name,
		Description: result.Description,
		Status:      result.Status,
		CreatedAt:   result.CreatedAt.Format(time.RFC3339),
	}, nil
}

// validateTag 验证标签数据
func (l *CreateTagLogic) validateTag(req *types.CreateTagReq) error {
	// 标签名称长度验证（2-50字符）
	if len(req.Name) < 2 || len(req.Name) > 50 {
		return fmt.Errorf("标签名称长度必须在2-50个字符之间")
	}

	// 标签名称格式验证（中文、英文、数字、下划线）
	namePattern := regexp.MustCompile(`^[\u4e00-\u9fa5a-zA-Z0-9_]+$`)
	if !namePattern.MatchString(req.Name) {
		return fmt.Errorf("标签名称只能包含中文、英文、数字和下划线")
	}

	// 标签描述长度验证（0-200字符）
	if len(req.Description) > 200 {
		return fmt.Errorf("标签描述长度不能超过200个字符")
	}

	// 状态值验证
	if req.Status != 0 && req.Status != 1 {
		return fmt.Errorf("状态值必须为0（禁用）或1（启用）")
	}

	return nil
}
