package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ainyx-users/config"
	"ainyx-users/internal/logger"
	"ainyx-users/internal/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load config
	cfg := config.Load()

	// Init logger
	logg := logger.New(cfg.Env)
	defer logg.Sync()

	// Create context for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Init Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "User DOB API",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	// Setup routes & dependencies (DB, services, handlers, middleware)
	if err := routes.Register(ctx, app, cfg, logg); err != nil {
		logg.Fatal("failed to register routes", logger.Error("err", err))
	}

	// Start server in separate goroutine
	go func() {
		if err := app.Listen(":" + cfg.HTTPPort); err != nil {
			log.Printf("fiber server error: %v", err)
			stop()
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
