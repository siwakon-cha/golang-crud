package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/internal/service"
	"github.com/moonshot/golang-crud/pkg/errors"
)

type MenuHandler struct {
	service service.MenuService
}

func NewMenuHandler(service service.MenuService) *MenuHandler {
	return &MenuHandler{service: service}
}

func (h *MenuHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
			Code:    fiber.StatusBadRequest,
		})
	}

	menu, err := h.service.Create(c.Context(), &req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(dto.SuccessResponse{
		Message: "menu created successfully",
		Data:    menu,
	})
}

func (h *MenuHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid menu id",
			Message: err.Error(),
			Code:    fiber.StatusBadRequest,
		})
	}

	menu, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(menu)
}

func (h *MenuHandler) List(c *fiber.Ctx) error {
	query := &dto.PaginationQuery{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 10),
		SortBy:   c.Query("sort_by", "created_at"),
		SortDir:  c.Query("sort_dir", "desc"),
		Search:   c.Query("search", ""),
		Category: c.Query("category", ""),
	}

	result, err := h.service.List(c.Context(), query)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(result)
}

func (h *MenuHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid menu id",
			Message: err.Error(),
			Code:    fiber.StatusBadRequest,
		})
	}

	var req dto.UpdateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
			Code:    fiber.StatusBadRequest,
		})
	}

	menu, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(dto.SuccessResponse{
		Message: "menu updated successfully",
		Data:    menu,
	})
}

func (h *MenuHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid menu id",
			Message: err.Error(),
			Code:    fiber.StatusBadRequest,
		})
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return handleError(c, err)
	}

	return c.JSON(dto.SuccessResponse{
		Message: "menu deleted successfully",
	})
}

func handleError(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*errors.AppError); ok {
		return c.Status(appErr.Code).JSON(dto.ErrorResponse{
			Error:   appErr.Err.Error(),
			Message: appErr.Message,
			Code:    appErr.Code,
		})
	}

	if err == errors.ErrNotFound {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
			Error:   "not found",
			Message: "resource not found",
			Code:    fiber.StatusNotFound,
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
		Error:   "internal server error",
		Message: err.Error(),
		Code:    fiber.StatusInternalServerError,
	})
}
