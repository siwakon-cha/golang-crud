package service

import (
	"context"
	"testing"

	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/repository"
	"github.com/moonshot/golang-crud/internal/repository/mocks"
	"github.com/moonshot/golang-crud/pkg/errors"
	"github.com/moonshot/golang-crud/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMenuService_Create(t *testing.T) {
	tests := []struct {
		name    string
		req     *dto.CreateMenuRequest
		setup   func(*mocks.MockMenuRepository)
		wantErr bool
	}{
		{
			name: "success - create menu",
			req:  fixtures.GetCreateMenuRequest(),
			setup: func(m *mocks.MockMenuRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*repository.Menu")).
					Run(func(args mock.Arguments) {
						menu := args.Get(1).(*repository.Menu)
						menu.ID = 1
					}).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error - repository error",
			req:  fixtures.GetCreateMenuRequest(),
			setup: func(m *mocks.MockMenuRepository) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*repository.Menu")).
					Return(assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockMenuRepository)
			tt.setup(mockRepo)

			service := NewMenuService(mockRepo)
			result, err := service.Create(context.Background(), tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Name, result.Name)
				assert.Equal(t, tt.req.Price, result.Price)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestMenuService_GetByID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		setup   func(*mocks.MockMenuRepository)
		wantErr bool
	}{
		{
			name: "success - get menu by id",
			id:   1,
			setup: func(m *mocks.MockMenuRepository) {
				m.On("FindByID", mock.Anything, int64(1)).
					Return(fixtures.GetMenuEntity(), nil)
			},
			wantErr: false,
		},
		{
			name: "error - menu not found",
			id:   999,
			setup: func(m *mocks.MockMenuRepository) {
				m.On("FindByID", mock.Anything, int64(999)).
					Return(nil, errors.ErrNotFound)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockMenuRepository)
			tt.setup(mockRepo)

			service := NewMenuService(mockRepo)
			result, err := service.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.id, result.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestMenuService_List(t *testing.T) {
	tests := []struct {
		name    string
		query   *dto.PaginationQuery
		setup   func(*mocks.MockMenuRepository)
		wantErr bool
	}{
		{
			name:  "success - list menus",
			query: fixtures.GetPaginationQuery(),
			setup: func(m *mocks.MockMenuRepository) {
				menus := fixtures.GetMenuEntities()
				m.On("FindAll", mock.Anything, mock.AnythingOfType("*dto.PaginationQuery")).
					Return(menus, int64(len(menus)), nil)
			},
			wantErr: false,
		},
		{
			name:  "error - repository error",
			query: fixtures.GetPaginationQuery(),
			setup: func(m *mocks.MockMenuRepository) {
				m.On("FindAll", mock.Anything, mock.AnythingOfType("*dto.PaginationQuery")).
					Return(nil, int64(0), assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockMenuRepository)
			tt.setup(mockRepo)

			service := NewMenuService(mockRepo)
			result, err := service.List(context.Background(), tt.query)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Len(t, result.Data, 2)
				assert.Equal(t, int64(2), result.Total)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestMenuService_Update(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		req     *dto.UpdateMenuRequest
		setup   func(*mocks.MockMenuRepository)
		wantErr bool
	}{
		{
			name: "success - update menu",
			id:   1,
			req:  fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuRepository) {
				menu := fixtures.GetMenuEntity()
				m.On("FindByID", mock.Anything, int64(1)).Return(menu, nil)
				m.On("Update", mock.Anything, mock.AnythingOfType("*repository.Menu")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error - menu not found",
			id:   999,
			req:  fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuRepository) {
				m.On("FindByID", mock.Anything, int64(999)).
					Return(nil, errors.ErrNotFound)
			},
			wantErr: true,
		},
		{
			name: "error - update failed",
			id:   1,
			req:  fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuRepository) {
				menu := fixtures.GetMenuEntity()
				m.On("FindByID", mock.Anything, int64(1)).Return(menu, nil)
				m.On("Update", mock.Anything, mock.AnythingOfType("*repository.Menu")).
					Return(assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockMenuRepository)
			tt.setup(mockRepo)

			service := NewMenuService(mockRepo)
			result, err := service.Update(context.Background(), tt.id, tt.req)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, *tt.req.Name, result.Name)
				assert.Equal(t, *tt.req.Price, result.Price)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestMenuService_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		setup   func(*mocks.MockMenuRepository)
		wantErr bool
	}{
		{
			name: "success - delete menu",
			id:   1,
			setup: func(m *mocks.MockMenuRepository) {
				m.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error - menu not found",
			id:   999,
			setup: func(m *mocks.MockMenuRepository) {
				m.On("Delete", mock.Anything, int64(999)).
					Return(errors.ErrNotFound)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(mocks.MockMenuRepository)
			tt.setup(mockRepo)

			service := NewMenuService(mockRepo)
			err := service.Delete(context.Background(), tt.id)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
