package routes

import (
	"context"
	"database/sql"

	"ainyx-users/config"
	sqlc "ainyx-users/db/sqlc"
	userhandler "ainyx-users/internal/handler"
	"ainyx-users/internal/middleware"
	"ainyx-users/internal/repository"
	"ainyx-users/internal/service"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// Register wires up dependencies and registers HTTP routes.
func Register(ctx context.Context, app *fiber.App, cfg config.Config, logger *zap.Logger) error {
	conn, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}

	if err := conn.PingContext(ctx); err != nil {
		return err
	}

	queries := sqlc.New(conn)
	userRepo := repository.NewUserRepository(queries)
	userSvc := service.NewUserService(userRepo)
	userHandler := userhandler.NewUserHandler(userSvc, logger)

	// Global middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(logger))

	// Routes
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)
	app.Get("/users", userHandler.ListUsers)

	return nil
}


