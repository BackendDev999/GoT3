package repo

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/Ley-code/Testing_Task_3/internal/domain"
)

// OrderMemory is a development stand-in for a real database.
type OrderMemory struct {
	mu     sync.RWMutex
	byID   map[string]*domain.Order
	nextID uint64
}

// NewOrderMemory returns an empty in-memory store.
func NewOrderMemory() *OrderMemory {
	return &OrderMemory{byID: make(map[string]*domain.Order)}
}

// Save assigns an ID if missing and stores the order.
func (r *OrderMemory) Save(ctx context.Context, o *domain.Order) error {
	_ = ctx
	if o.ID == "" {
		n := atomic.AddUint64(&r.nextID, 1)
		o.ID = fmt.Sprintf("ord_%d", n)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *o
	r.byID[o.ID] = &cp
	return nil
}

// Count returns how many orders are stored.
func (r *OrderMemory) Count(ctx context.Context) (int, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.byID), nil
}
