package routes

import (
	"TodoApp/handlers"
	"TodoApp/middlewares"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func SetupRoutes(app *fiber.App) {
	// Swagger endpoint
	app.Get("/swagger/*", swagger.HandlerDefault)

	// API groups
	api := app.Group("/api")

	// Auth endpoints (JWT not required)
	SetupAuthRoutes(api)

	// Todo endpoints (JWT required)
	SetupTodoRoutes(api)
}

func SetupAuthRoutes(api fiber.Router) {
	auth := api.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)
}

func SetupTodoRoutes(api fiber.Router) {
	todos := api.Group("/todos", middlewares.JWTProtected())
	todos.Get("/", handlers.GetTodos)
	todos.Post("/", handlers.CreateTodo)
	todos.Put("/:id", handlers.UpdateTodo)
	todos.Delete("/:id", handlers.DeleteTodo)
}
