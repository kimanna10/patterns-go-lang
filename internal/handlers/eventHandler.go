package handlers

import (
	"patterns/internal/models"
	"patterns/internal/services"

	"github.com/gofiber/fiber/v3"
)

type RegistrationHandler struct {
	service *services.RegistrationService
}

func NewRegistrationHandler(service *services.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{service: service}
}

func (h *RegistrationHandler) Registration(c fiber.Ctx) error {
	var req models.RegistrationRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(err.Error())
	}
	res, err := h.service.Registration(&req)
	if err != nil {
		return c.Status(400).JSON(err.Error())
	}
	return c.JSON(res)
}
