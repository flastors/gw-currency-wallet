package handler

import (
	"errors"
	"github.com/flastors/gw-currency-wallet/pkg/logging"

	"github.com/gofiber/fiber/v3"
)

func ErrorHandler(logger *logging.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		var e *fiber.Error
		if errors.As(err, &e) {
			code = e.Code
		}
		if code >= 500 {
			ctx := c.Context()
			logger.ErrorWithReqID(ctx, "Request error", err)
			return c.Status(code).JSON(fiber.Map{
				"error": "Internal Server Error",
			})
		}
		return c.SendStatus(code)
	}
}
