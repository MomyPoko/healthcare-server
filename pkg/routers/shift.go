package routers

import (
	"healthcare/internal/handler"
	"healthcare/pkg/middleware"

	"github.com/gofiber/fiber/v2"
)

func ShiftRoutes(r fiber.Router, h *handler.ShiftHandler) {
	r.Post("/", middleware.RequireRole("head_nurse"), h.CreateShift)
	r.Post("/shift-assignments", middleware.RequireRole("head_nurse"), h.AssignShift)
	r.Get("/my-schedule", h.GetMySchedule)
	r.Get("/", middleware.RequireRole("head_nurse"), h.GetAllShifts)
}