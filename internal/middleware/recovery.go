package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/pkg/logger"
)

func Recovery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("Panic recovered: %v", r)

				c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
					Error:   "internal server error",
					Message: "an unexpected error occurred",
					Code:    fiber.StatusInternalServerError,
				})
			}
		}()

		return c.Next()
	}
}
