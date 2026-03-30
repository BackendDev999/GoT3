package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/Ley-code/Testing_Task_3/internal/observability"
	"github.com/Ley-code/Testing_Task_3/internal/usecase"
)

// Server exposes HTTP routes for the order API (transport layer).
type Server struct {
	Orders *usecase.OrderService
}

type createOrderBody struct {
	CustomerID  string `json:"customer_id"`
	AmountCents int    `json:"amount_cents"`
}

type orderJSON struct {
	ID          string `json:"id"`
	CustomerID  string `json:"customer_id"`
	Status      string `json:"status"`
	AmountCents int    `json:"amount_cents"`
}

// NewMux registers all HTTP routes.
func (s *Server) NewMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/demo", s.handleDemo)
	mux.HandleFunc("/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleCreateOrder(w, r)
	})
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleDemo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctx, span := observability.StartSpan(ctx, "handler.demo")
	defer span.End()

	o, err := s.Orders.CreateOrder(ctx, "demo-customer", 100)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, orderJSON{
		ID: o.ID, CustomerID: o.CustomerID, Status: o.Status, AmountCents: o.AmountCents,
	})
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctx, span := observability.StartSpan(ctx, "handler.CreateOrder")
	defer span.End()

	var body createOrderBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	o, err := s.Orders.CreateOrder(ctx, body.CustomerID, body.AmountCents)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusCreated, orderJSON{
		ID: o.ID, CustomerID: o.CustomerID, Status: o.Status, AmountCents: o.AmountCents,
	})
}

func (s *Server) writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func (s *Server) writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
