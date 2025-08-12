package handlers

import (
	"TodoApp/db"
	"TodoApp/models"
	"TodoApp/utils"
	"context"

	"github.com/gofiber/fiber/v2"
)

// Register godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param user body models.UserResponseReq true "User registration data"
// @Success 200 {object} models.User
// @Failure 400 {string} string "Geçersiz veri"
// @Failure 500 {string} string "Internal server error"
// @Router /api/auth/register [post]
func Register(c *fiber.Ctx) error {

	var userReq models.UserResponseReq
	if err := c.BodyParser(&userReq); err != nil {
		return c.Status(400).SendString("Invalid data")
	}

	hashedPassword := utils.HashPassword(userReq.Password)

	var userID int
	err := db.Pool.QueryRow(context.Background(),
		`INSERT INTO users (username, password, is_active) VALUES ($1, $2, $3) RETURNING id`,
		userReq.Username, hashedPassword, true).Scan(&userID)

	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	responseUser := models.User{
		ID:       userID,
		Username: userReq.Username,
		Password: hashedPassword,
		IsActive: true,
	}
	return c.JSON(responseUser)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param user body models.UserResponseReq true "User login credentials"
// @Success 200 {object} map[string]string
// @Failure 400 {string} string "Geçersiz veri"
// @Failure 401 {string} string "Geçersiz kullanıcı adı veya şifre"
// @Failure 500 {string} string "Token oluşturulamadı"
// @Router /api/auth/login [post]
func Login(c *fiber.Ctx) error {
	var userReq models.UserResponseReq
	if err := c.BodyParser(&userReq); err != nil {
		return c.Status(400).SendString("Invalid data")
	}

	var dbUser models.User
	err := db.Pool.QueryRow(context.Background(),
		`SELECT id, password FROM users WHERE username=$1 AND is_active=true`, userReq.Username).
		Scan(&dbUser.ID, &dbUser.Password)

	if err != nil || utils.HashPassword(userReq.Password) != dbUser.Password {
		return c.Status(401).SendString("Invalid username or password")
	}

	token, err := utils.GenerateJWT(dbUser.ID)
	if err != nil {
		return c.Status(500).SendString("Token has not been created")
	}

	return c.JSON(fiber.Map{
		"token":    token,
		"user_id":  dbUser.ID,
		"username": userReq.Username,
	})
}
