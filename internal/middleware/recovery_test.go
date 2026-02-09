package middleware

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/moonshot/golang-crud/pkg/logger"
	"github.com/stretchr/testify/assert"
)

func TestRecovery(t *testing.T) {
	// Setup logger
	loggerInstance := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: io.Discard,
	})
	logger.SetGlobalLogger(loggerInstance)

	app := fiber.New()
	app.Use(Recovery())
	app.Get("/panic", func(c *fiber.Ctx) error {
		panic("test panic")
	})

	req := httptest.NewRequest("GET", "/panic", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}

func TestRecoveryNoPanic(t *testing.T) {
	// Setup logger
	loggerInstance := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: io.Discard,
	})
	logger.SetGlobalLogger(loggerInstance)

	app := fiber.New()
	app.Use(Recovery())
	app.Get("/ok", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest("GET", "/ok", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
