package middlewares

import (
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"github.com/flastors/gw-currency-wallet/pkg/utils/reqid"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

func RequestLogger(logger *logging.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx := c.Context()
		start := time.Now()

		ip := c.IP()
		ctx = reqid.NewContext(ctx)
		c.SetContext(ctx)
		resErr := c.Next()

		if c.Response().StatusCode() == 0 {
			c.Status(http.StatusOK)
		}

		duration := time.Since(start)
		logger.InfoWithReqID(ctx, "New Request", "method", c.Method(), "uri", c.Path(), "from", ip, "status", c.Response().StatusCode(), "duration_ms", duration.Milliseconds())
		return resErr
	}
}
