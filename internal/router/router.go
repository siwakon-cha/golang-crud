package router

import (
	"github.com/gofiber/fiber/v2"
	httpHandler "github.com/moonshot/golang-crud/internal/handler/http"
	"github.com/moonshot/golang-crud/internal/middleware"
)

type RouterConfig struct {
	MenuHandler *httpHandler.MenuHandler
}

func Setup(cfg *RouterConfig) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
		AppName:      "Menu CRUD API",
	})

	// Global middleware
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())
	app.Use(middleware.CORS())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"service": "menu-crud-api",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// Menu routes
	menus := api.Group("/menus")
	menus.Post("/", cfg.MenuHandler.Create)
	menus.Get("/", cfg.MenuHandler.List)
	menus.Get("/:id", cfg.MenuHandler.GetByID)
	menus.Put("/:id", cfg.MenuHandler.Update)
	menus.Delete("/:id", cfg.MenuHandler.Delete)

	return app
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   err.Error(),
		"message": "an error occurred",
		"code":    code,
	})
}
