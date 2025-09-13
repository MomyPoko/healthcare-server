package handler

import (
	"fmt"
	"healthcare/internal/model"
	"healthcare/internal/service"

	"github.com/gofiber/fiber/v2"
)

type ShiftHandler struct {
	shiftService service.ShiftService
}

func NewShiftHandler(shiftService service.ShiftService) *ShiftHandler {
	return &ShiftHandler{shiftService: shiftService}
}

func (h *ShiftHandler) CreateShift(c *fiber.Ctx) error {
	var input model.Shift
	if err := c.BodyParser(&input); err != nil {
		fmt.Println("BODY PARSE ERROR:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := h.shiftService.CreateShift(input); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create shift"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Shift created successfully"})
}

func (h *ShiftHandler) AssignShift(c *fiber.Ctx) error {
	var input model.ShiftAssignment
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := h.shiftService.AssignShift(input); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to assign shift"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Shift assigned successfully"})
}

func (h *ShiftHandler) GetMySchedule(c *fiber.Ctx) error {
	name := c.Locals("user_name").(string)

	shifts, err := h.shiftService.GetMySchedule(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(shifts)
}

func (h *ShiftHandler) GetAllShifts(c *fiber.Ctx) error {
	shifts, err := h.shiftService.GetAllShifts()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get shifts",
		})
	}
	return c.JSON(shifts)
}
