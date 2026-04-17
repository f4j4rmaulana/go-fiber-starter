package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"go-fiber-starter/cmd/router"
	"go-fiber-starter/config"
	"go-fiber-starter/internal/shared/database"
	"go-fiber-starter/internal/shared/logger"
	redisClient "go-fiber-starter/internal/shared/redis"
	"go-fiber-starter/internal/shared/storage"
)

func main() {
	// 1. Load config from .env / environment variables
	config.Load()

	// 2. Initialise logger
	logger.Init()

	// 3. Initialise database
	database.Connect()

	// 4. Initialise Redis (optional)
	redisClient.Connect()

	// 5. Initialise MinIO
	storage.Connect()

	// 6. Setup Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Go Fiber Starter",
	})

	// 6. Global middlewares
	app.Use(recover.New())
	app.Use(fiberlogger.New())

	// 7. Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "go-fiber-starter",
		})
	})

	// 8. Register module routes
	router.Register(app)

	// 9. Start server
	addr := ":" + config.App.AppPort
	log.Printf("[main] server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("[main] server failed: %v", err)
	}
}
