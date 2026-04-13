package app

import (
	"database/sql"
	"net/http"
	"order-service/internal/infrastructure/payment"
	"order-service/internal/repository/postgres"
	delivery "order-service/internal/transport/http"
	"order-service/internal/usecase"
	"time"
)

type App struct {
	Handler *delivery.Handler
}

func NewApp(db *sql.DB, paymentURL string) *App {
	httpClient := &http.Client{
		Timeout: 2 * time.Second,
	}
	repo := postgres.NewOrderRepo(db)
	paymentAdapter := payment.NewHTTPAdapter(httpClient, paymentURL)
	getUc := usecase.NewGetOrder(repo)
	cancelUc := usecase.NewCancelOrder(repo)
	createOrderUc := usecase.NewCreateOrder(repo, paymentAdapter)
	h := delivery.NewHandler(createOrderUc, getUc, cancelUc)
	return &App{Handler: h}
}
