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
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/handlers"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/repository"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/pos-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/database"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("pos-service")
	logger.Init(cfg.ServiceName, cfg.Environment)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	transactionRepo := repository.NewTransactionRepository(pool)
	registerRepo := repository.NewRegisterRepository(pool)
	shiftRepo := repository.NewShiftRepository(pool)

	posSvc := service.NewPOSService(transactionRepo, registerRepo, shiftRepo)

	transactionHandler := handlers.NewTransactionHandler(posSvc)
	shiftHandler := handlers.NewShiftHandler(posSvc)
	registerHandler := handlers.NewRegisterHandler(posSvc)

	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.Recovery)
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Store-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"healthy","service":"pos-service"}`)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.JWTAuth(cfg.JWT.Secret))

		r.Route("/transactions", func(r chi.Router) {
			r.Post("/", transactionHandler.CreateTransaction)
			r.Get("/", transactionHandler.ListTransactions)
			r.Get("/{id}", transactionHandler.GetTransaction)
			r.Post("/{id}/items", transactionHandler.AddItem)
			r.Delete("/{id}/items/{itemId}", transactionHandler.RemoveItem)
			r.Post("/{id}/payments", transactionHandler.AddPayment)
			r.Post("/{id}/complete", transactionHandler.CompleteTransaction)
			r.Post("/{id}/void", transactionHandler.VoidTransaction)
			r.Post("/{id}/suspend", transactionHandler.SuspendTransaction)
			r.Post("/{id}/resume", transactionHandler.ResumeTransaction)
			r.Post("/{id}/refund", transactionHandler.RefundTransaction)
			r.Get("/{id}/receipt", transactionHandler.GetReceipt)
		})

		r.Route("/shifts", func(r chi.Router) {
			r.Post("/open", shiftHandler.OpenShift)
			r.Post("/{id}/close", shiftHandler.CloseShift)
			r.Get("/{id}", shiftHandler.GetShift)
			r.Get("/current", shiftHandler.GetCurrentShift)
			r.Post("/{id}/cash-drop", shiftHandler.CashDrop)
			r.Get("/{id}/summary", shiftHandler.GetShiftSummary)
		})

		r.Route("/registers", func(r chi.Router) {
			r.Get("/", registerHandler.ListRegisters)
			r.Post("/", registerHandler.CreateRegister)
			r.Get("/{id}", registerHandler.GetRegister)
			r.Put("/{id}", registerHandler.UpdateRegister)
		})
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Int("port", cfg.Port).Msg("POS service starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down POS service")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("server forced shutdown")
	}
	log.Info().Msg("POS service stopped")
}
