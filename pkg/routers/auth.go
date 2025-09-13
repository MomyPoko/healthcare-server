package routers

import (
	"healthcare/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(r fiber.Router, h *handler.AuthHandler) {
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)       
}