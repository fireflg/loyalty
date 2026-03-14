package main

import (
	"context"
	"fmt"
	"github.com/fireflg/loyalty/internal/config"
	"github.com/fireflg/loyalty/internal/infrastructure/postgres"
	"github.com/fireflg/loyalty/internal/middleware"
	"github.com/fireflg/loyalty/internal/order"
	"github.com/fireflg/loyalty/internal/user"
	"github.com/fireflg/loyalty/internal/withdrawals"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Load()

	dsn := cfg.DatabaseURI
	pg, err := NewPGXPool(dsn)
	if err != nil {
		log.Fatal(err)
	}

	orderRepo := postgres.NewOrderRepository(pg)
	orderService := order.NewService(orderRepo)
	orderHandler := order.NewHandler(orderService)
	fmt.Println(orderService.GetOrderByOrderNumber(context.TODO(), "12345678902"))

	userRepo := postgres.NewUserRepository(pg)
	jwtSecret := "super-secret-key-123"
	userService := user.NewUserService(userRepo, jwtSecret)
	userHandler := user.NewHandler(userService)

	withdrawalsRepo := postgres.NewWithdrawalsRepository(pg)
	withdrawalsService := withdrawals.NewService(orderRepo, withdrawalsRepo)
	withdrawalsHandler := withdrawals.NewHandler(withdrawalsService)

	accrualHandler := order.NewAccrualHandler(orderService)

	r := chi.NewRouter()

	r.Use(middleware.LoggingMiddleware)
	r.Use(middleware.GzipMiddleware)

	r.Post("/api/user/register", userHandler.Register)
	r.Post("/api/user/login", userHandler.Login)

	r.With(middleware.RateLimitMiddleware(10, time.Minute)).Get("/api/orders/{number}", accrualHandler.GetAccrual)

	authMiddleware := middleware.AuthMiddleware(jwtSecret)

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)

		r.Post("/api/user/orders", orderHandler.UploadOrder)

		r.Get("/api/user/orders", orderHandler.GetOrders)

		r.Route("/api/user", func(r chi.Router) {
			withdrawals.SetupRoutes(r, withdrawalsHandler)
		})
	})

	err = http.ListenAndServe(cfg.RunAddress, r)
	if err != nil {
		log.Fatal(err)
	}
}
