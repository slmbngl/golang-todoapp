package handlers

import (
	"TodoApp/db"
	"TodoApp/models"
	"context"

	"github.com/gofiber/fiber/v2"
)

// GetTodos godoc
// @Summary Get user's todos
// @Description Get all todos for authenticated user
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Todo
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /api/todos [get]
func GetTodos(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	rows, err := db.Pool.Query(context.Background(),
		"SELECT id, title, explanation, status, user_id, created_at FROM todos WHERE user_id = $1", userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var todos []models.Todo
	for rows.Next() {
		var t models.Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Explanation, &t.Status, &t.UserID, &t.CreatedAt)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		todos = append(todos, t)
	}

	return c.JSON(todos)
}

// CreateTodo godoc
// @Summary Create a new todo
// @Description Create a new todo for authenticated user
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param todo body models.TodoResponseReq true "Todo data"
// @Success 201 {object} models.TodoResponseReq
// @Failure 400 {string} string "Bad request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /api/todos [post]
func CreateTodo(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)

	var todoReq models.TodoResponseReq
	if err := c.BodyParser(&todoReq); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid data"})
	}
	var todo models.Todo
	if err := c.BodyParser(&todo); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid data"})
	}

	todo.UserID = userID

	err := db.Pool.QueryRow(context.Background(),
		"INSERT INTO todos (title, explanation, user_id) VALUES ($1, $2, $3) RETURNING id, created_at",
		todoReq.Title, todoReq.Explanation, userID).Scan(&todo.ID, &todo.CreatedAt)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	responseTodo := models.Todo{
		ID:          todo.ID,
		Title:       todoReq.Title,
		Explanation: todoReq.Explanation,
		Status:      todo.Status,
		UserID:      todo.UserID,
		CreatedAt:   todo.CreatedAt,
	}
	return c.Status(201).JSON(responseTodo)
}

// UpdateTodo godoc
// @Summary Update a todo
// @Description Update a todo for authenticated user
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Todo ID"
// @Param todo body models.TodoResponseReq true "Todo data"
// @Success 200 {object} map[string]string
// @Failure 400 {string} string "Bad request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /api/todos/{id} [put]
func UpdateTodo(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	id := c.Params("id")

	var todoReq models.TodoResponseReq
	if err := c.BodyParser(&todoReq); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid data"})
	}

	var todo models.Todo
	if err := c.BodyParser(&todo); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid data"})
	}

	result, err := db.Pool.Exec(context.Background(),
		"UPDATE todos SET title=$1, explanation=$2, status=$3 WHERE id=$4 AND user_id=$5",
		todoReq.Title, todoReq.Explanation, todo.Status, id, userID)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Todo has not been found or you do not have permission to update it"})
	}

	return c.JSON(fiber.Map{"message": "Todo successfully updated"})
}

// DeleteTodo godoc
// @Summary Delete a todo
// @Description Delete a todo for authenticated user
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Todo ID"
// @Success 200 {object} map[string]string
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /api/todos/{id} [delete]
func DeleteTodo(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	id := c.Params("id")

	result, err := db.Pool.Exec(context.Background(),
		"DELETE FROM todos WHERE id=$1 AND user_id=$2", id, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Todo has not been found or you do not have permission to delete it"})
	}

	return c.JSON(fiber.Map{"message": "Todo successfully deleted"})
}
