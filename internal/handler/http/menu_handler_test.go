package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/service/mocks"
	"github.com/moonshot/golang-crud/pkg/errors"
	"github.com/moonshot/golang-crud/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupTestApp(handler *MenuHandler) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Post("/menus", handler.Create)
	app.Get("/menus/:id", handler.GetByID)
	app.Get("/menus", handler.List)
	app.Put("/menus/:id", handler.Update)
	app.Delete("/menus/:id", handler.Delete)

	return app
}

func TestMenuHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		setup          func(*mocks.MockMenuService)
		expectedStatus int
	}{
		{
			name: "success - create menu",
			body: fixtures.GetCreateMenuRequest(),
			setup: func(m *mocks.MockMenuService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*dto.CreateMenuRequest")).
					Return(fixtures.GetMenuResponse(), nil)
			},
			expectedStatus: fiber.StatusCreated,
		},
		{
			name: "error - invalid request body",
			body: "invalid json",
			setup: func(m *mocks.MockMenuService) {
				// No service call expected
			},
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name: "error - service error",
			body: fixtures.GetCreateMenuRequest(),
			setup: func(m *mocks.MockMenuService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*dto.CreateMenuRequest")).
					Return(nil, assert.AnError)
			},
			expectedStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockMenuService)
			tt.setup(mockService)

			handler := NewMenuHandler(mockService)
			app := setupTestApp(handler)

			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest("POST", "/menus", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestMenuHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setup          func(*mocks.MockMenuService)
		expectedStatus int
	}{
		{
			name: "success - get menu by id",
			id:   "1",
			setup: func(m *mocks.MockMenuService) {
				m.On("GetByID", mock.Anything, int64(1)).
					Return(fixtures.GetMenuResponse(), nil)
			},
			expectedStatus: fiber.StatusOK,
		},
		{
			name: "error - invalid id",
			id:   "invalid",
			setup: func(m *mocks.MockMenuService) {
				// No service call expected
			},
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name: "error - menu not found",
			id:   "999",
			setup: func(m *mocks.MockMenuService) {
				m.On("GetByID", mock.Anything, int64(999)).
					Return(nil, errors.ErrNotFound)
			},
			expectedStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockMenuService)
			tt.setup(mockService)

			handler := NewMenuHandler(mockService)
			app := setupTestApp(handler)

			req := httptest.NewRequest("GET", fmt.Sprintf("/menus/%s", tt.id), nil)
			resp, err := app.Test(req)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestMenuHandler_List(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setup          func(*mocks.MockMenuService)
		expectedStatus int
	}{
		{
			name:        "success - list menus",
			queryParams: "?page=1&page_size=10",
			setup: func(m *mocks.MockMenuService) {
				m.On("List", mock.Anything, mock.AnythingOfType("*dto.PaginationQuery")).
					Return(&dto.MenuListResponse{
						Data:       []dto.MenuResponse{*fixtures.GetMenuResponse()},
						Total:      1,
						Page:       1,
						PageSize:   10,
						TotalPages: 1,
					}, nil)
			},
			expectedStatus: fiber.StatusOK,
		},
		{
			name:        "success - list menus with default params",
			queryParams: "",
			setup: func(m *mocks.MockMenuService) {
				m.On("List", mock.Anything, mock.AnythingOfType("*dto.PaginationQuery")).
					Return(&dto.MenuListResponse{
						Data:       []dto.MenuResponse{*fixtures.GetMenuResponse()},
						Total:      1,
						Page:       1,
						PageSize:   10,
						TotalPages: 1,
					}, nil)
			},
			expectedStatus: fiber.StatusOK,
		},
		{
			name:        "error - service error",
			queryParams: "?page=1&page_size=10",
			setup: func(m *mocks.MockMenuService) {
				m.On("List", mock.Anything, mock.AnythingOfType("*dto.PaginationQuery")).
					Return(nil, assert.AnError)
			},
			expectedStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockMenuService)
			tt.setup(mockService)

			handler := NewMenuHandler(mockService)
			app := setupTestApp(handler)

			req := httptest.NewRequest("GET", "/menus"+tt.queryParams, nil)
			resp, err := app.Test(req)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestMenuHandler_Update(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		body           interface{}
		setup          func(*mocks.MockMenuService)
		expectedStatus int
	}{
		{
			name: "success - update menu",
			id:   "1",
			body: fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuService) {
				m.On("Update", mock.Anything, int64(1), mock.AnythingOfType("*dto.UpdateMenuRequest")).
					Return(fixtures.GetMenuResponse(), nil)
			},
			expectedStatus: fiber.StatusOK,
		},
		{
			name: "error - invalid id",
			id:   "invalid",
			body: fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuService) {
				// No service call expected
			},
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name: "error - invalid request body",
			id:   "1",
			body: "invalid json",
			setup: func(m *mocks.MockMenuService) {
				// No service call expected
			},
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name: "error - menu not found",
			id:   "999",
			body: fixtures.GetUpdateMenuRequest(),
			setup: func(m *mocks.MockMenuService) {
				m.On("Update", mock.Anything, int64(999), mock.AnythingOfType("*dto.UpdateMenuRequest")).
					Return(nil, errors.ErrNotFound)
			},
			expectedStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockMenuService)
			tt.setup(mockService)

			handler := NewMenuHandler(mockService)
			app := setupTestApp(handler)

			bodyBytes, _ := json.Marshal(tt.body)
			req := httptest.NewRequest("PUT", fmt.Sprintf("/menus/%s", tt.id), bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			mockService.AssertExpectations(t)
		})
	}
}

func TestMenuHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setup          func(*mocks.MockMenuService)
		expectedStatus int
	}{
		{
			name: "success - delete menu",
			id:   "1",
			setup: func(m *mocks.MockMenuService) {
				m.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			expectedStatus: fiber.StatusOK,
		},
		{
			name: "error - invalid id",
			id:   "invalid",
			setup: func(m *mocks.MockMenuService) {
				// No service call expected
			},
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name: "error - menu not found",
			id:   "999",
			setup: func(m *mocks.MockMenuService) {
				m.On("Delete", mock.Anything, int64(999)).
					Return(errors.NotFound("menu not found"))
			},
			expectedStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(mocks.MockMenuService)
			tt.setup(mockService)

			handler := NewMenuHandler(mockService)
			app := setupTestApp(handler)

			req := httptest.NewRequest("DELETE", fmt.Sprintf("/menus/%s", tt.id), nil)
			resp, err := app.Test(req)

			assert.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			// Verify response body for success case
			if tt.expectedStatus == fiber.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				var response dto.SuccessResponse
				json.Unmarshal(body, &response)
				assert.Equal(t, "menu deleted successfully", response.Message)
			}

			mockService.AssertExpectations(t)
		})
	}
}
