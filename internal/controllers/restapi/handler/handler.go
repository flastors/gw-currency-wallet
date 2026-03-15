package handler

import "github.com/gofiber/fiber/v3"

type Handler interface {
	RegisterRoutes(r fiber.Router)
}
