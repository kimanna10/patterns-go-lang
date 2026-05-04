package services

import (
	"patterns/internal/models"
	"patterns/internal/patterns"
	"patterns/internal/repository"
)

type RegistrationService struct {
	repo repository.EventRepository
}

func NewRegistrationService(repo repository.EventRepository) *RegistrationService {
	return &RegistrationService{repo: repo}
}

func (s *RegistrationService) Registration(req *models.RegistrationRequest) (*models.Response, error) {
	ctx := &models.Context{Req: req}

	// Chain of Responsibility pattern
	validate := &patterns.ValidateHandler{}
	loadEvent := &patterns.LoadEventHandler{Repo: s.repo}
	capacity := &patterns.CapacityHandler{}
	price := &patterns.PriceHandler{}
	payment := &patterns.PaymentHandler{}
	create := &patterns.CreateRegistrationHandler{Repo: s.repo}
	update := &patterns.UpdateHandler{Repo: s.repo}

	validate.SetNext(loadEvent)
	loadEvent.SetNext(capacity)
	capacity.SetNext(price)
	price.SetNext(payment)
	payment.SetNext(create)
	create.SetNext(update)

	if err := validate.Handle(ctx); err != nil {
		return nil, err
	}
	// ---------------------------------

	// Go-style Chain of Responsibility
	// steps := []patterns.Step{
	// 	patterns.Validate,
	// 	patterns.LoadEvent(s.repo),
	// 	patterns.CheckCapacity,
	// 	patterns.CalculatePrice,
	// 	patterns.ProcessPayment,
	// 	patterns.CreateRegistration(s.repo),
	// 	patterns.UpdateEvent(s.repo),
	// }

	// for _, step := range steps {
	// 	if err := step(ctx); err != nil {
	// 		return nil, err
	// 	}
	// }
	// ---------------------------------

	return &models.Response{
		Status:     "success",
		EventTitle: ctx.Event.Title,
		TotalPrice: ctx.TotalPrice,
		Paid:       ctx.Paid,
	}, nil
}
