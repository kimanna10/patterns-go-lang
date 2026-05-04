package patterns

// Strategy pattern общее поведение
type PaymentStartegy interface {
	Pay(amount float64) bool
}

// Стратегия-1 для оплаты картой
type CardPayment struct{}

func (c *CardPayment) Pay(amount float64) bool {
	if amount < 0 {
		return false
	}
	return true
}

// Стратегия-2 для оплаты наличными
type CashPayment struct{}

func (c *CashPayment) Pay(amount float64) bool {
	return true
}

// Контекст для использования стратегий оплаты
type PaymentContext struct {
	strategy PaymentStartegy
}

func (p *PaymentContext) SetStrategy(strategy PaymentStartegy) {
	p.strategy = strategy
}

func (p *PaymentContext) Execute(amount float64) bool {
	return p.strategy.Pay(amount)
}
