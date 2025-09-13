package routers

import (
	"healthcare/internal/handler"
	"healthcare/pkg/middleware"

	"github.com/gofiber/fiber/v2"
)

func LeaveRoutes(r fiber.Router, h *handler.LeaveRequestHandler) {
	r.Post("/", h.RequestLeave)
	r.Get("/", middleware.RequireRole("head_nurse"), h.ListLeaves)
	r.Put("/:leave_request_id/approve", middleware.RequireRole("head_nurse"), h.ApproveLeave)
}