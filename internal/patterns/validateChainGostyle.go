package patterns

import (
	"errors"
	"patterns/internal/models"
	"patterns/internal/repository"
)

type Step func(ctx *models.Context) error

func Validate(ctx *models.Context) error {
	if ctx.Req == nil {
		return errors.New("request is nil")
	}
	if ctx.Req.Email == "" {
		return errors.New("email required")
	}
	if ctx.Req.Quantity <= 0 {
		return errors.New("invalid quantity")
	}
	return nil
}

func LoadEvent(repo repository.EventRepository) Step {
	return func(ctx *models.Context) error {
		e, err := repo.GetByID(ctx.Req.EventID)
		if err != nil {
			return err
		}
		ctx.Event = e
		return nil
	}
}

func CheckCapacity(ctx *models.Context) error {
	if ctx.Event == nil {
		return errors.New("event not loaded")
	}
	if ctx.Event.Available < ctx.Req.Quantity {
		return errors.New("not enough seats")
	}
	return nil
}

func CalculatePrice(ctx *models.Context) error {
	if ctx.Event == nil {
		return errors.New("event not loaded")
	}
	ctx.TotalPrice = ctx.Event.BasePrice * float64(ctx.Req.Quantity)
	return nil
}

func ProcessPayment(ctx *models.Context) error {
	p := &PaymentContext{}
	if ctx.TotalPrice <= 0 {
		return errors.New("invalid total price")
	}

	switch ctx.Req.PaymentMethod {
	case models.PaymentCard:
		p.SetStrategy(&CardPayment{})
	case models.PaymentCash:
		p.SetStrategy(&CashPayment{})
	default:
		return errors.New("invalid payment method")
	}
	if !p.Execute(ctx.TotalPrice) {
		return errors.New("payment failed")
	}

	ctx.Paid = true
	return nil
}

func CreateRegistration(repo repository.EventRepository) Step {
	return func(ctx *models.Context) error {
		if ctx.Event == nil {
			return errors.New("event not loaded")
		}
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

		return repo.CreateRegistration(reg)
	}
}

func UpdateEvent(repo repository.EventRepository) Step {
	return func(ctx *models.Context) error {
		if ctx.Event == nil {
			return errors.New("event not loaded")
		}
		newAvailable := ctx.Event.Available - ctx.Req.Quantity
		return repo.UpdateAvailable(ctx.Event.ID, newAvailable)
	}
}
