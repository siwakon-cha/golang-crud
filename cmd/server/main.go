package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/moonshot/golang-crud/internal/config"
	httpHandler "github.com/moonshot/golang-crud/internal/handler/http"
	"github.com/moonshot/golang-crud/internal/repository"
	"github.com/moonshot/golang-crud/internal/router"
	"github.com/moonshot/golang-crud/internal/service"
	"github.com/moonshot/golang-crud/pkg/database"
	"github.com/moonshot/golang-crud/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	loggerInstance := logger.New(logger.Config{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
		Output: os.Stdout,
	})
	logger.SetGlobalLogger(loggerInstance)

	logger.Info("Starting Menu CRUD API server...")
	logger.Infof("Environment: %s", cfg.App.Environment)
	logger.Infof("Port: %s", cfg.App.Port)

	// Initialize database connection
	ctx := context.Background()
	dbPool, err := database.NewPool(ctx, database.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Database:        cfg.Database.Database,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	})
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close(dbPool)

	logger.Info("Database connected successfully")

	// Initialize repositories
	menuRepo := repository.NewMenuRepository(dbPool)

	// Initialize services
	menuService := service.NewMenuService(menuRepo)

	// Initialize handlers
	menuHandler := httpHandler.NewMenuHandler(menuService)

	// Setup router
	app := router.Setup(&router.RouterConfig{
		MenuHandler: menuHandler,
	})

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		logger.Infof("Server listening on port %s", cfg.App.Port)
		if err := app.Listen(addr); err != nil {
			logger.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with 10 second timeout
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited gracefully")
}
