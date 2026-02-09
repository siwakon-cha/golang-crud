package middleware

import (
	"io"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/pkg/logger"
	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	// Setup logger
	loggerInstance := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: io.Discard, // Discard logs during testing
	})
	logger.SetGlobalLogger(loggerInstance)

	app := fiber.New()
	app.Use(Logger())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestLoggerWithError(t *testing.T) {
	// Setup logger
	loggerInstance := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: io.Discard,
	})
	logger.SetGlobalLogger(loggerInstance)

	app := fiber.New()
	app.Use(Logger())
	app.Get("/error", func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusInternalServerError, "test error")
	})

	req := httptest.NewRequest("GET", "/error", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}

func init() {
	// Initialize logger for tests
	loggerInstance := logger.New(logger.Config{
		Level:  "debug",
		Format: "json",
		Output: os.Stdout,
	})
	logger.SetGlobalLogger(loggerInstance)
}
