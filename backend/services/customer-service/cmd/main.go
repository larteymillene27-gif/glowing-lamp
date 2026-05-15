package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/handlers"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/repository"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/database"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	mw "github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("customer-service")
	cfg.Port = 8082
	logger.Init(cfg.ServiceName, cfg.Environment)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Database)
	if err != nil { log.Fatal().Err(err).Msg("db connect failed") }
	defer pool.Close()

	customerRepo := repository.NewCustomerRepository(pool)
	loyaltyRepo := repository.NewLoyaltyRepository(pool)
	customerSvc := service.NewCustomerService(customerRepo, loyaltyRepo)
	customerHandler := handlers.NewCustomerHandler(customerSvc)
	loyaltyHandler := handlers.NewLoyaltyHandler(customerSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.RealIP, mw.RequestLogger, mw.Recovery)
	r.Use(chimw.Timeout(60*time.Second))
	r.Use(cors.Handler(cors.Options{AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET","POST","PUT","DELETE","OPTIONS"}, AllowedHeaders: []string{"Accept","Authorization","Content-Type"}, AllowCredentials: true}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"healthy","service":"customer-service"}`)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(mw.JWTAuth(cfg.JWT.Secret))
		r.Route("/customers", func(r chi.Router) {
			r.Get("/", customerHandler.ListCustomers)
			r.Post("/", customerHandler.CreateCustomer)
			r.Get("/{id}", customerHandler.GetCustomer)
			r.Put("/{id}", customerHandler.UpdateCustomer)
			r.Get("/search", customerHandler.SearchCustomers)
			r.Get("/member/{number}", customerHandler.GetByMemberNumber)
		})
		r.Route("/loyalty", func(r chi.Router) {
			r.Get("/{customerId}/balance", loyaltyHandler.GetBalance)
			r.Post("/{customerId}/earn", loyaltyHandler.EarnPoints)
			r.Post("/{customerId}/redeem", loyaltyHandler.RedeemPoints)
			r.Get("/{customerId}/history", loyaltyHandler.GetHistory)
		})
	})

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: r, ReadTimeout: 15*time.Second, WriteTimeout: 30*time.Second}
	go func() {
		log.Info().Int("port", cfg.Port).Msg("Customer service starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatal().Err(err).Msg("server failed") }
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, sc := context.WithTimeout(context.Background(), 30*time.Second)
	defer sc()
	srv.Shutdown(shutdownCtx)
}
