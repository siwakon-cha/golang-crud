package mocks

import (
	"context"

	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/stretchr/testify/mock"
)

type MockMenuService struct {
	mock.Mock
}

func (m *MockMenuService) Create(ctx context.Context, req *dto.CreateMenuRequest) (*dto.MenuResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.MenuResponse), args.Error(1)
}

func (m *MockMenuService) GetByID(ctx context.Context, id int64) (*dto.MenuResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.MenuResponse), args.Error(1)
}

func (m *MockMenuService) List(ctx context.Context, query *dto.PaginationQuery) (*dto.MenuListResponse, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.MenuListResponse), args.Error(1)
}

func (m *MockMenuService) Update(ctx context.Context, id int64, req *dto.UpdateMenuRequest) (*dto.MenuResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.MenuResponse), args.Error(1)
}

func (m *MockMenuService) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
