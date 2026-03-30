package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/Ley-code/Testing_Task_3/internal/config"
	"github.com/Ley-code/Testing_Task_3/internal/handler"
	"github.com/Ley-code/Testing_Task_3/internal/observability"
	"github.com/Ley-code/Testing_Task_3/internal/repo"
	"github.com/Ley-code/Testing_Task_3/internal/usecase"
)

// Bootstrap: config → observability → repo → use case → HTTP handler (cmd/app entrypoint).

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("warning: load .env: %v", err)
	}

	logger := observability.NewLogger(nil)
	metrics := observability.NewOrderMetrics("order")

	orderRepo := repo.NewOrderMemory()
	orders := &usecase.OrderService{
		Repo:    orderRepo,
		Log:     logger,
		Metrics: metrics,
	}
	srv := &handler.Server{Orders: orders}
	mux := srv.NewMux()

	addr := config.ListenAddr()
	log.Printf("listening on %s (GET /health /metrics /demo POST /v1/orders)", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
