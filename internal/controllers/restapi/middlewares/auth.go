package middlewares

import (
	"context"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func Auth(usecase ports.UserUsecase) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing Authorization header",
			})
		}
		authorizationString := strings.Split(authHeader, " ")
		if len(authorizationString) != 2 || strings.ToLower(authorizationString[0]) != "bearer" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid Authorization header format",
			})
		}
		token := authorizationString[1]
		userID, err := usecase.ValidateToken(token)
		if err != nil {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid token",
			})
		}
		c.SetContext(context.WithValue(c.Context(), "userID", userID))
		return c.Next()
	}
}
