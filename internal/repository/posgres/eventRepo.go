package posgres

import (
	"database/sql"
	"patterns/internal/models"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (p *PostgresRepository) GetByID(id int) (*models.Event, error) {
	row := p.db.QueryRow(`SELECT id, title, base_price, capacity, available 
	FROM events WHERE id = $1`,
		id,
	)
	var event models.Event
	if err := row.Scan(&event.ID, &event.Title, &event.BasePrice, &event.Capacity, &event.Available); err != nil {
		return nil, err
	}
	return &event, nil
}

func (p *PostgresRepository) UpdateAvailable(id int, available int) error {
	_, err := p.db.Exec(`UPDATE events SET available = $1 WHERE id = $2`, available, id)
	return err
}

func (p *PostgresRepository) CreateRegistration(reg *models.Registration) error {
	row := p.db.QueryRow(`INSERT INTO registrations (event_id, email, quantity, total_price, status)
	VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		reg.EventID, reg.Email, reg.Quantity, reg.TotalPrice, reg.Status,
	)

	if err := row.Scan(&reg.ID); err != nil {
		return err
	}
	return nil
}
