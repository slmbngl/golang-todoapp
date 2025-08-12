package main

import (
	"TodoApp/db"
	"TodoApp/routes"

	_ "TodoApp/docs" // for swagger documentation

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// @title           Todo API
// @version         1.0
// @description     This is the main entry point for the Todo API application
// @host            localhost:4504
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description please enter your token with "Bearer " prefix for JWT token

func main() {
	// Database connection
	db.Connect()

	// Initialize Fiber app
	app := fiber.New()

	// Middlewares
	app.Use(logger.New())
	app.Use(cors.New())

	// Setup all routes
	routes.SetupRoutes(app)

	// Start server
	app.Listen(":4504")
}
