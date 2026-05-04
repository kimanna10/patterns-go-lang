package inmemory

import (
	"errors"
	"patterns/internal/models"
	"sync"
)

// Реализация репозитория для хранения данных в памяти
type MemoryRepository struct {
	mu sync.RWMutex

	events        map[int]*models.Event
	registrations map[int]*models.Registration

	nextEventID        int
	nextRegistrationID int
}

func NewMemoryRepository() *MemoryRepository {
	r := &MemoryRepository{
		events:             make(map[int]*models.Event),
		registrations:      make(map[int]*models.Registration),
		nextEventID:        1,
		nextRegistrationID: 1,
	}
	// сиды (чтобы сразу можно было тестить)
	r.seed()

	return r
}

func (m *MemoryRepository) seed() {
	m.events[1] = &models.Event{
		ID:        1,
		Title:     "Dance Battle",
		BasePrice: 10,
		Capacity:  100,
		Available: 100,
	}

	m.events[2] = &models.Event{
		ID:        2,
		Title:     "HipHop Workshop",
		BasePrice: 20,
		Capacity:  50,
		Available: 50,
	}

	m.nextEventID = 3
}

func (m *MemoryRepository) GetByID(id int) (*models.Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	event, ok := m.events[id]
	if !ok {
		return nil, errors.New("event not found")
	}

	return event, nil
}

func (m *MemoryRepository) UpdateAvailable(id int, available int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	event, ok := m.events[id]
	if !ok {
		return errors.New("event not found")
	}

	if available < 0 {
		return errors.New("invalid available value")
	}

	event.Available = available
	return nil
}

func (m *MemoryRepository) CreateRegistration(r *models.Registration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	r.ID = m.nextRegistrationID
	m.nextRegistrationID++

	m.registrations[r.ID] = r

	return nil
}
