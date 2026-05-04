package models

type PaymentMethod string

const (
	PaymentCard PaymentMethod = "card"
	PaymentCash PaymentMethod = "cash"
)

// Модель мероприятия
type Event struct {
	ID        int     `json:"id"`
	Title     string  `json:"title"`
	BasePrice float64 `json:"base_price"` // Базовая цена билета
	Capacity  int     `json:"capacity"`   // Общая вместимость мероприятия
	Available int     `json:"available"`  // Количество доступных билетов
}

// Модель запроса на регистрацию
type RegistrationRequest struct {
	EventID       int           `json:"event_id"`       // ID мероприятия
	Email         string        `json:"email"`          // Email покупателя
	TicketType    string        `json:"ticket_type"`    // Тип билета (например, "Детский", "Взрослый")
	PaymentMethod PaymentMethod `json:"payment_method"` // Способ оплаты (например, "карта", "начличные")
	Quantity      int           `json:"quantity"`       // Количество билетов
}

// Модель регистрации
type Registration struct {
	ID         int     `json:"id"`
	EventID    int     `json:"event_id"`    // ID мероприятия
	Email      string  `json:"email"`       // Email покупателя
	Quantity   int     `json:"quantity"`    // Количество билетов
	TotalPrice float64 `json:"total_price"` // Общая стоимость заказа
	Status     string  `json:"status"`      // Статус заказа (например, "оплачен", "ожидает оплаты")
}

// Контекст для обработки цепочки обязанностей
type Context struct {
	Req        *RegistrationRequest // Входящий запрос на регистрацию
	Event      *Event               // Загруженное мероприятие
	TotalPrice float64              // Общая стоимость заказа
	Paid       bool                 // Статус оплаты
}

// Ответ на запрос регистрации
type Response struct {
	Status     string  `json:"status"`      // Статус ответа (например, "success", "error")
	EventTitle string  `json:"event_title"` // Название мероприятия
	TotalPrice float64 `json:"total_price"` // Общая стоимость заказа
	Paid       bool    `json:"paid"`        // Статус оплаты
}
