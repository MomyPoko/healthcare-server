package handler

import (
	"healthcare/internal/model"
	"healthcare/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type LeaveRequestHandler struct {
	leaveRequestService service.LeaveRequestService
}

func NewLeaveRequestHandler(leaveRequestService service.LeaveRequestService) *LeaveRequestHandler {
	return &LeaveRequestHandler{leaveRequestService: leaveRequestService}
}

func (h *LeaveRequestHandler) RequestLeave(c *fiber.Ctx) error {
	var input model.LeaveRequest
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.leaveRequestService.RequestLeave(input); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Leave request submitted successfully"})
}

func (h *LeaveRequestHandler) ListLeaves(c *fiber.Ctx) error {
	leaves, err := h.leaveRequestService.ListLeaves()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(leaves)
}

func (h *LeaveRequestHandler) ApproveLeave(c *fiber.Ctx) error {
	idParam := c.Params("leave_request_id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid leave request ID"})
	}

	var input struct {
		Status string 
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	
	approverIDString := c.Locals("user_id")
	approverID, ok := approverIDString.(int64)
if !ok {
    return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user ID"})
}

	if err := h.leaveRequestService.ApproveLeave(id, input.Status, approverID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Leave request updated successfully"})
}