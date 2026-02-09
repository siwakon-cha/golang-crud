package service

import (
	"context"
	"math"

	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/repository"
	"github.com/moonshot/golang-crud/pkg/errors"
)

type MenuService interface {
	Create(ctx context.Context, req *dto.CreateMenuRequest) (*dto.MenuResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.MenuResponse, error)
	List(ctx context.Context, query *dto.PaginationQuery) (*dto.MenuListResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateMenuRequest) (*dto.MenuResponse, error)
	Delete(ctx context.Context, id int64) error
}

type menuService struct {
	repo repository.MenuRepository
}

func NewMenuService(repo repository.MenuRepository) MenuService {
	return &menuService{repo: repo}
}

func (s *menuService) Create(ctx context.Context, req *dto.CreateMenuRequest) (*dto.MenuResponse, error) {
	menu := &repository.Menu{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		IsAvailable: req.IsAvailable,
	}

	if err := s.repo.Create(ctx, menu); err != nil {
		return nil, err
	}

	return mapMenuToResponse(menu), nil
}

func (s *menuService) GetByID(ctx context.Context, id int64) (*dto.MenuResponse, error) {
	menu, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapMenuToResponse(menu), nil
}

func (s *menuService) List(ctx context.Context, query *dto.PaginationQuery) (*dto.MenuListResponse, error) {
	query.Normalize()

	menus, total, err := s.repo.FindAll(ctx, query)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.MenuResponse, len(menus))
	for i, menu := range menus {
		responses[i] = *mapMenuToResponse(menu)
	}

	totalPages := int(math.Ceil(float64(total) / float64(query.PageSize)))

	return &dto.MenuListResponse{
		Data:       responses,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *menuService) Update(ctx context.Context, id int64, req *dto.UpdateMenuRequest) (*dto.MenuResponse, error) {
	menu, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update only provided fields
	if req.Name != nil {
		menu.Name = *req.Name
	}
	if req.Description != nil {
		menu.Description = *req.Description
	}
	if req.Price != nil {
		menu.Price = *req.Price
	}
	if req.Category != nil {
		menu.Category = *req.Category
	}
	if req.IsAvailable != nil {
		menu.IsAvailable = *req.IsAvailable
	}

	if err := s.repo.Update(ctx, menu); err != nil {
		return nil, err
	}

	return mapMenuToResponse(menu), nil
}

func (s *menuService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if err == errors.ErrNotFound {
			return errors.NotFound("menu not found")
		}
		return err
	}

	return nil
}

func mapMenuToResponse(menu *repository.Menu) *dto.MenuResponse {
	return &dto.MenuResponse{
		ID:          menu.ID,
		Name:        menu.Name,
		Description: menu.Description,
		Price:       menu.Price,
		Category:    menu.Category,
		IsAvailable: menu.IsAvailable,
		CreatedAt:   menu.CreatedAt,
		UpdatedAt:   menu.UpdatedAt,
	}
}
