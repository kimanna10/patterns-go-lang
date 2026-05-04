package repository

import (
	"patterns/internal/models"
)

type EventRepository interface {
	GetByID(id int) (*models.Event, error)
	UpdateAvailable(id int, available int) error
	CreateRegistration(reg *models.Registration) error
}
