package main

import (
	"patterns/internal/database"
	"patterns/internal/handlers"
	"patterns/internal/repository/posgres"
	"patterns/internal/routes"
	"patterns/internal/services"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	db := database.GetDB()
	repo := posgres.NewPostgresRepository(db)

	//repo := inmemory.NewMemoryRepository()
	service := services.NewRegistrationService(repo)
	handler := handlers.NewRegistrationHandler(service)

	routes.Setup(app, handler)

	app.Listen(":3000")
}
