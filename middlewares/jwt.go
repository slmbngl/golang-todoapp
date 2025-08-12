package middlewares

import (
	"TodoApp/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func JWTProtected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenStr := c.Get("Authorization")

		// Bearer token formatını kontrol et
		if tokenStr == "" || !strings.HasPrefix(tokenStr, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Authorization header gerekli (Bearer token)",
			})
		}

		// Bearer prefix'ini kaldır
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		token, err := utils.ParseJWT(tokenStr)
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Geçersiz token",
			})
		}

		// Token'dan user_id'yi al ve context'e kaydet
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if userID, exists := claims["user_id"]; exists {
				c.Locals("user_id", int(userID.(float64)))
			}
		}

		return c.Next()
	}
}
