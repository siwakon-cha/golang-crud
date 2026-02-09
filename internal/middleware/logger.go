package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/pkg/logger"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Log request
		duration := time.Since(start)
		status := c.Response().StatusCode()

		logger.Infof(
			"%s %s - Status: %d - Duration: %v",
			c.Method(),
			c.Path(),
			status,
			duration,
		)

		return err
	}
}
