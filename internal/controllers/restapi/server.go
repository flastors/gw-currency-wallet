package restapi

import (
	"context"
	"fmt"
	"github.com/flastors/gw-currency-wallet/internal/config"
	_ "github.com/flastors/gw-currency-wallet/internal/controllers/restapi/docs"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/handler"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/middlewares"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	v1 "github.com/flastors/gw-currency-wallet/internal/controllers/restapi/v1"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	fiberSwagger "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	fiberRecover "github.com/gofiber/fiber/v3/middleware/recover"

	"net/http"
	"time"
)

type Server struct {
	server *fiber.App
	cfg    config.RestAPIConfig
	logger *logging.Logger
}

func NewServer(usecases ports.Usecases, cfg config.RestAPIConfig, logger *logging.Logger) *Server {
	server := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: handler.ErrorHandler(logger),
	})

	RegisterRoutes(server, usecases, &cfg, logger)

	return &Server{
		server: server,
		cfg:    cfg,
		logger: logger,
	}
}

func (s *Server) Start(_ context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	s.logger.Info(context.Background(), "Starting server", addr)
	return s.server.Listen(addr, fiber.ListenConfig{
		DisableStartupMessage: s.cfg.DisableStartupMessage,
		ShutdownTimeout:       s.cfg.ShutDownTimeout,
		EnablePrintRoutes:     true,
	})
}

func (s *Server) Stop(_ context.Context) error {
	s.logger.Info(context.Background(), "Stopping server gracefully")
	return s.server.Shutdown()
}

// @title WalletService API
// @version 1.0
// @description REST API for WalletService
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func RegisterRoutes(r fiber.Router, usecases ports.Usecases, cfg *config.RestAPIConfig, logger *logging.Logger) {
	logger.Info(context.Background(), "Registering Middlewares")
	// Регистрация общих middleware для всех маршрутов
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
	}))
	r.Use(fiberRecover.New(fiberRecover.Config{
		EnableStackTrace: cfg.EnablePanicStackTrace,
	}))
	r.Use(middlewares.RequestLogger(logger))

	// Регистрация вспомогательных маршрутов
	logger.Info(context.Background(), "Registering Swagger route")
	r.Get("/swagger/*", fiberSwagger.HandlerDefault)
	r.Get("/health", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Регистрация маршрутов API
	logger.Info(context.Background(), "Registering API routes")
	r.Route("/api", func(r fiber.Router) {
		v1Router := v1.NewRouterV1(usecases, logger)
		v1Router.RegisterRoutes(r)
	})
}
