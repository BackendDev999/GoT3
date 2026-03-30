package domain

import "context"

// Order is the order aggregate (minimal fields for the task flow).
type Order struct {
	ID          string
	CustomerID  string
	Status      string
	AmountCents int
}

// OrderRepository persists orders (integration tests use a real DB; the app uses an in-memory impl).
type OrderRepository interface {
	Save(ctx context.Context, o *Order) error
	Count(ctx context.Context) (int, error)
}
