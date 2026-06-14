package main

import (
	"database/sql"

	_ "github.com/lib/pq"

	"github.com/gofiber/fiber/v2"

	"github.com/srikar-vidya/go-user-api/config"
	"github.com/srikar-vidya/go-user-api/internal/handler"
	"github.com/srikar-vidya/go-user-api/internal/logger"
	"github.com/srikar-vidya/go-user-api/internal/repository"
	"github.com/srikar-vidya/go-user-api/internal/service"
	"github.com/srikar-vidya/go-user-api/internal/middleware"
)

func main() {

	logger.Init()
	defer logger.Log.Sync()

	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Log.Fatal("Failed to connect to database")
	}

	err = db.Ping()
	if err != nil {
		logger.Log.Fatal("Failed to ping database")
	}

	logger.Log.Info("Database connected successfully")

	repo := repository.NewUserRepository(db)
	svc := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(svc)

	app := fiber.New()

	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Go User API Running 🚀")
	})

	// User Routes
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users", userHandler.ListUsers)
	app.Get("/users/:id", userHandler.GetUser)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)

	logger.Log.Info("Server starting on port " + cfg.Port)

	if err := app.Listen(":" + cfg.Port); err != nil {
		logger.Log.Fatal("Failed to start server")
	}
}
