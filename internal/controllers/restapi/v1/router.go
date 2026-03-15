package v1

import (
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"github.com/flastors/gw-currency-wallet/pkg/logging"

	"github.com/gofiber/fiber/v3"
)

type RouterV1 struct {
	usecases ports.Usecases
	logger   *logging.Logger
}

func NewRouterV1(usecases ports.Usecases, logger *logging.Logger) *RouterV1 {
	return &RouterV1{
		usecases: usecases,
		logger:   logger,
	}
}

func (r *RouterV1) RegisterRoutes(router fiber.Router) {
	router.Route("/v1", func(router fiber.Router) {

		walletHandler := NewWalletHandler(r.usecases, r.logger)
		walletHandler.RegisterRoutes(router)

		userHandler := NewUserHandler(r.usecases, r.logger)
		userHandler.RegisterRoutes(router)
	})
}
