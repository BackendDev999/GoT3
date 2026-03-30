package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/Ley-code/Testing_Task_3/internal/domain"
	"github.com/Ley-code/Testing_Task_3/internal/observability"
)

// ErrInvalidInput is returned when request fields fail validation.
var ErrInvalidInput = errors.New("invalid input")

// OrderService orchestrates order creation (application / use-case layer).
type OrderService struct {
	Repo    domain.OrderRepository
	Log     *observability.Logger
	Metrics *observability.OrderMetrics
}

// CreateOrder validates input, persists the order, and records observability signals.
func (s *OrderService) CreateOrder(ctx context.Context, customerID string, amountCents int) (*domain.Order, error) {
	ctx, span := observability.StartSpan(ctx, "usecase.OrderService.CreateOrder")
	defer span.End()

	v0 := time.Now()
	if customerID == "" || amountCents <= 0 {
		s.Metrics.ObserveStep("validation", time.Since(v0))
		return nil, ErrInvalidInput
	}
	s.Metrics.ObserveStep("validation", time.Since(v0))

	o := &domain.Order{
		CustomerID:  customerID,
		Status:      "pending",
		AmountCents: amountCents,
	}
	if err := s.Repo.Save(ctx, o); err != nil {
		s.Log.Error(ctx, "order save failed", err, false, logrus.Fields{"customer_id": customerID})
		return nil, err
	}

	n, err := s.Repo.Count(ctx)
	if err == nil {
		s.Metrics.SetPending(float64(n))
	}
	s.Metrics.IncCreated(o.Status, "standard")
	s.Log.Info(ctx, "order created", logrus.Fields{"order_id": o.ID, "customer_id": customerID})

	return o, nil
}
