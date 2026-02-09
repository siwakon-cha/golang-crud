package fixtures

import (
	"time"

	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/repository"
)

func GetMenuEntity() *repository.Menu {
	return &repository.Menu{
		ID:          1,
		Name:        "Pad Thai",
		Description: "Traditional Thai stir-fried noodles",
		Price:       120.00,
		Category:    "Main Course",
		IsAvailable: true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func GetMenuEntities() []*repository.Menu {
	return []*repository.Menu{
		{
			ID:          1,
			Name:        "Pad Thai",
			Description: "Traditional Thai stir-fried noodles",
			Price:       120.00,
			Category:    "Main Course",
			IsAvailable: true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			Name:        "Tom Yum",
			Description: "Spicy Thai soup",
			Price:       150.00,
			Category:    "Soup",
			IsAvailable: true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
}

func GetCreateMenuRequest() *dto.CreateMenuRequest {
	return &dto.CreateMenuRequest{
		Name:        "Pad Thai",
		Description: "Traditional Thai stir-fried noodles",
		Price:       120.00,
		Category:    "Main Course",
		IsAvailable: true,
	}
}

func GetUpdateMenuRequest() *dto.UpdateMenuRequest {
	name := "Updated Pad Thai"
	price := 130.00
	return &dto.UpdateMenuRequest{
		Name:  &name,
		Price: &price,
	}
}

func GetMenuResponse() *dto.MenuResponse {
	return &dto.MenuResponse{
		ID:          1,
		Name:        "Pad Thai",
		Description: "Traditional Thai stir-fried noodles",
		Price:       120.00,
		Category:    "Main Course",
		IsAvailable: true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func GetPaginationQuery() *dto.PaginationQuery {
	return &dto.PaginationQuery{
		Page:     1,
		PageSize: 10,
		SortBy:   "created_at",
		SortDir:  "desc",
	}
}
