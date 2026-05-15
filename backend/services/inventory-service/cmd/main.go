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
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/handlers"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/repository"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/database"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("inventory-service")
	cfg.Port = 8081
	logger.Init(cfg.ServiceName, cfg.Environment)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	inventoryRepo := repository.NewInventoryRepository(pool)
	productRepo := repository.NewProductRepository(pool)
	supplierRepo := repository.NewSupplierRepository(pool)
	purchaseOrderRepo := repository.NewPurchaseOrderRepository(pool)

	inventorySvc := service.NewInventoryService(inventoryRepo, productRepo, supplierRepo, purchaseOrderRepo)

	inventoryHandler := handlers.NewInventoryHandler(inventorySvc)
	productHandler := handlers.NewProductHandler(inventorySvc)
	supplierHandler := handlers.NewSupplierHandler(inventorySvc)
	purchaseOrderHandler := handlers.NewPurchaseOrderHandler(inventorySvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.Recovery)
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"healthy","service":"inventory-service"}`)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.JWTAuth(cfg.JWT.Secret))

		r.Route("/products", func(r chi.Router) {
			r.Get("/", productHandler.ListProducts)
			r.Post("/", productHandler.CreateProduct)
			r.Get("/{id}", productHandler.GetProduct)
			r.Put("/{id}", productHandler.UpdateProduct)
			r.Get("/search", productHandler.SearchProducts)
			r.Get("/barcode/{barcode}", productHandler.GetByBarcode)
		})

		r.Route("/inventory", func(r chi.Router) {
			r.Get("/", inventoryHandler.GetInventory)
			r.Post("/adjust", inventoryHandler.AdjustStock)
			r.Get("/movements", inventoryHandler.GetMovements)
			r.Get("/low-stock", inventoryHandler.GetLowStock)
			r.Get("/expiring", inventoryHandler.GetExpiring)
			r.Post("/count", inventoryHandler.StockCount)
		})

		r.Route("/suppliers", func(r chi.Router) {
			r.Get("/", supplierHandler.ListSuppliers)
			r.Post("/", supplierHandler.CreateSupplier)
			r.Get("/{id}", supplierHandler.GetSupplier)
			r.Put("/{id}", supplierHandler.UpdateSupplier)
		})

		r.Route("/purchase-orders", func(r chi.Router) {
			r.Get("/", purchaseOrderHandler.ListPurchaseOrders)
			r.Post("/", purchaseOrderHandler.CreatePurchaseOrder)
			r.Get("/{id}", purchaseOrderHandler.GetPurchaseOrder)
			r.Post("/{id}/approve", purchaseOrderHandler.ApprovePurchaseOrder)
			r.Post("/{id}/receive", purchaseOrderHandler.ReceivePurchaseOrder)
			r.Post("/{id}/cancel", purchaseOrderHandler.CancelPurchaseOrder)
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
		log.Info().Int("port", cfg.Port).Msg("Inventory service starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down inventory service")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)
}
