package mocks

import (
	"context"

	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/repository"
	"github.com/stretchr/testify/mock"
)

type MockMenuRepository struct {
	mock.Mock
}

func (m *MockMenuRepository) Create(ctx context.Context, menu *repository.Menu) error {
	args := m.Called(ctx, menu)
	return args.Error(0)
}

func (m *MockMenuRepository) FindByID(ctx context.Context, id int64) (*repository.Menu, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Menu), args.Error(1)
}

func (m *MockMenuRepository) FindAll(ctx context.Context, query *dto.PaginationQuery) ([]*repository.Menu, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*repository.Menu), args.Get(1).(int64), args.Error(2)
}

func (m *MockMenuRepository) Update(ctx context.Context, menu *repository.Menu) error {
	args := m.Called(ctx, menu)
	return args.Error(0)
}

func (m *MockMenuRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
