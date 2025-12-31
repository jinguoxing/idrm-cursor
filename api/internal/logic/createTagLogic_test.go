package logic

import (
	"context"
	"testing"
	"time"

	"idrm/api/internal/svc"
	"idrm/api/internal/types"
	"idrm/model/tag_management/tag"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTagModel Mock TagModel接口
type MockTagModel struct {
	mock.Mock
}

func (m *MockTagModel) Insert(ctx context.Context, data *tag.Tag) (*tag.Tag, error) {
	args := m.Called(ctx, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tag.Tag), args.Error(1)
}

func (m *MockTagModel) FindOne(ctx context.Context, id int64) (*tag.Tag, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tag.Tag), args.Error(1)
}

func (m *MockTagModel) FindByName(ctx context.Context, name string) (*tag.Tag, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tag.Tag), args.Error(1)
}

func (m *MockTagModel) Update(ctx context.Context, data *tag.Tag) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTagModel) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTagModel) List(ctx context.Context, page, pageSize int, keyword string) ([]*tag.Tag, int64, error) {
	args := m.Called(ctx, page, pageSize, keyword)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*tag.Tag), args.Get(1).(int64), args.Error(2)
}

func (m *MockTagModel) CountByResourceCount(ctx context.Context) ([]*tag.TagStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tag.TagStats), args.Error(1)
}

func (m *MockTagModel) CheckInUse(ctx context.Context, tagId int64) (bool, error) {
	args := m.Called(ctx, tagId)
	return args.Bool(0), args.Error(1)
}

func (m *MockTagModel) WithTx(tx interface{}) tag.Model {
	args := m.Called(tx)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(tag.Model)
}

func (m *MockTagModel) Trans(ctx context.Context, fn func(ctx context.Context, model tag.Model) error) error {
	args := m.Called(ctx, fn)
	return args.Error(0)
}

// TestCreateTagLogic_CreateTag 测试CreateTag方法
func TestCreateTagLogic_CreateTag(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		req       *types.CreateTagReq
		setupMock func(*MockTagModel)
		wantErr   bool
		checkResp func(*testing.T, *types.CreateTagResp)
	}{
		{
			name: "正常创建标签",
			req: &types.CreateTagReq{
				Name:        "测试标签",
				Description: "这是一个测试标签",
				Status:      1,
			},
			setupMock: func(m *MockTagModel) {
				// FindByName返回ErrNotFound（标签不存在）
				m.On("FindByName", ctx, "测试标签").Return(nil, tag.ErrNotFound)
				// Insert返回创建的标签
				m.On("Insert", ctx, mock.AnythingOfType("*tag.Tag")).Return(&tag.Tag{
					Id:          1,
					Name:        "测试标签",
					Description: "这是一个测试标签",
					Status:      1,
					CreatedAt:   time.Now(),
				}, nil)
			},
			wantErr: false,
			checkResp: func(t *testing.T, resp *types.CreateTagResp) {
				assert.NotNil(t, resp)
				assert.Equal(t, int64(1), resp.Id)
				assert.Equal(t, "测试标签", resp.Name)
			},
		},
		{
			name: "标签名称重复",
			req: &types.CreateTagReq{
				Name:        "已存在的标签",
				Description: "描述",
				Status:      1,
			},
			setupMock: func(m *MockTagModel) {
				// FindByName返回已存在的标签
				m.On("FindByName", ctx, "已存在的标签").Return(&tag.Tag{
					Id:   1,
					Name: "已存在的标签",
				}, nil)
			},
			wantErr: true,
		},
		{
			name: "标签名称格式错误（太短）",
			req: &types.CreateTagReq{
				Name:        "a",
				Description: "描述",
				Status:      1,
			},
			setupMock: func(m *MockTagModel) {
				// 不需要Mock，因为会在验证阶段失败
			},
			wantErr: true,
		},
		{
			name: "标签名称格式错误（包含特殊字符）",
			req: &types.CreateTagReq{
				Name:        "标签@测试",
				Description: "描述",
				Status:      1,
			},
			setupMock: func(m *MockTagModel) {
				// 不需要Mock，因为会在验证阶段失败
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建Mock
			mockTagModel := new(MockTagModel)
			tt.setupMock(mockTagModel)

			// 创建ServiceContext
			svcCtx := &svc.ServiceContext{
				TagModel: mockTagModel,
			}

			// 创建Logic
			logic := NewCreateTagLogic(ctx, svcCtx)

			// 执行测试
			resp, err := logic.CreateTag(tt.req)

			// 验证结果
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateTag() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.checkResp != nil {
				tt.checkResp(t, resp)
			}

			// 验证Mock调用
			mockTagModel.AssertExpectations(t)
		})
	}
}

