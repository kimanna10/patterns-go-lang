package patterns

import (
	"errors"
	"patterns/internal/models"

	"patterns/internal/repository"
)

type Handler interface {
	Handle(ctx *models.Context) error
	SetNext(handler Handler)
}

// Проверка email - обработчик
type ValidateHandler struct {
	next Handler
}

func (h *ValidateHandler) Handle(ctx *models.Context) error {
	if ctx.Req.Email == "" {
		return errors.New("email required!")
	}
	if ctx.Req.Quantity <= 0 {
		return errors.New("invalid quantity")
	}

	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}

func (h *ValidateHandler) SetNext(handler Handler) {
	h.next = handler
}

// Проверка мероприятия
type LoadEventHandler struct {
	next Handler
	Repo repository.EventRepository
}

func (h *LoadEventHandler) Handle(ctx *models.Context) error {
	event, err := h.Repo.GetByID(ctx.Req.EventID)
	if err != nil {
		return err
	}
	ctx.Event = event
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}
func (h *LoadEventHandler) SetNext(handler Handler) {
	h.next = handler
}

// Проверка количества билетов
type CapacityHandler struct {
	next Handler
}

func (h *CapacityHandler) Handle(ctx *models.Context) error {
	if ctx.Event == nil {
		return errors.New("event not loaded")
	}
	if ctx.Event.Available < ctx.Req.Quantity {
		return errors.New("not enough tickets!")
	}
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}

func (h *CapacityHandler) SetNext(handler Handler) {
	h.next = handler
}

// Проверка суммы оплаты
type PriceHandler struct {
	next Handler
}

func (h *PriceHandler) Handle(ctx *models.Context) error {
	if ctx.Event == nil {
		return errors.New("event not loaded")
	}
	ctx.TotalPrice = ctx.Event.BasePrice * float64(ctx.Req.Quantity)
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}
func (h *PriceHandler) SetNext(handler Handler) {
	h.next = handler
}

// Проверка метода оплаты
type PaymentHandler struct {
	next Handler
}

func (h *PaymentHandler) Handle(ctx *models.Context) error {
	p := &PaymentContext{}

	switch ctx.Req.PaymentMethod {
	case models.PaymentCard:
		p.SetStrategy(&CardPayment{})
	case models.PaymentCash:
		p.SetStrategy(&CashPayment{})
	default:
		return errors.New("invalid payment method")
	}

	if !p.Execute(ctx.TotalPrice) {
		return errors.New("payment failed!")
	}

	ctx.Paid = true
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}

func (h *PaymentHandler) SetNext(handler Handler) {
	h.next = handler
}

// Создание регистрации
type CreateRegistrationHandler struct {
	next Handler
	Repo repository.EventRepository
}

func (h *CreateRegistrationHandler) Handle(ctx *models.Context) error {
	status := "pending"
	if ctx.Paid {
		status = "paid"
	}

	reg := &models.Registration{
		EventID:    ctx.Event.ID,
		Email:      ctx.Req.Email,
		Quantity:   ctx.Req.Quantity,
		TotalPrice: ctx.TotalPrice,
		Status:     status,
	}

	if err := h.Repo.CreateRegistration(reg); err != nil {
		return err
	}

	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return nil
}

func (h *CreateRegistrationHandler) SetNext(handler Handler) {
	h.next = handler
}

// Обновление количества доступных мест
type UpdateHandler struct {
	Repo repository.EventRepository
}

func (h *UpdateHandler) Handle(ctx *models.Context) error {
	if ctx.Event == nil {
		return errors.New("event not loaded")
	}
	available := ctx.Event.Available - ctx.Req.Quantity
	return h.Repo.UpdateAvailable(ctx.Event.ID, available)
}
func (h *UpdateHandler) SetNext(handler Handler) {
	// последний шаг цепочки, нет следующего обработчика
}
