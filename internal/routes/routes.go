package routes

import (
	"patterns/internal/handlers"

	"github.com/gofiber/fiber/v3"
)

func Setup(app *fiber.App, h *handlers.RegistrationHandler) {
	app.Post("/register", h.Registration)
}
