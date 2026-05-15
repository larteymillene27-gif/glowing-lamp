package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	mw "github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("api-gateway")
	cfg.Port = 8000
	logger.Init(cfg.ServiceName, cfg.Environment)

	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.RealIP, mw.RequestLogger, mw.Recovery)
	r.Use(chimw.Timeout(120*time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:8000"},
		AllowedMethods:   []string{"GET","POST","PUT","PATCH","DELETE","OPTIONS"},
		AllowedHeaders:   []string{"Accept","Authorization","Content-Type","X-Store-ID","X-Request-ID"},
		ExposedHeaders:   []string{"Link","X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"healthy","service":"api-gateway","version":"1.0.0"}`)
	})

	services := map[string]string{
		"/api/v1/transactions": "http://localhost:8080",
		"/api/v1/shifts":      "http://localhost:8080",
		"/api/v1/registers":   "http://localhost:8080",
		"/api/v1/products":    "http://localhost:8081",
		"/api/v1/inventory":   "http://localhost:8081",
		"/api/v1/suppliers":   "http://localhost:8081",
		"/api/v1/purchase-orders": "http://localhost:8081",
		"/api/v1/customers":   "http://localhost:8082",
		"/api/v1/loyalty":     "http://localhost:8082",
		"/api/v1/accounts":    "http://localhost:8083",
		"/api/v1/journal-entries": "http://localhost:8083",
		"/api/v1/reconciliation": "http://localhost:8083",
		"/api/v1/reports":     "http://localhost:8083",
		"/api/v1/prices":      "http://localhost:8084",
		"/api/v1/promotions":  "http://localhost:8084",
		"/api/v1/coupons":     "http://localhost:8084",
		"/api/v1/tax":         "http://localhost:8084",
		"/api/v1/auth":        "http://localhost:8085",
	}

	for path, target := range services {
		targetURL, _ := url.Parse(target)
		proxy := httputil.NewSingleHostReverseProxy(targetURL)
		r.Handle(path+"/*", proxy)
		r.Handle(path, proxy)
	}

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: r, ReadTimeout: 30*time.Second, WriteTimeout: 60*time.Second}
	go func() {
		log.Info().Int("port", cfg.Port).Msg("API Gateway starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatal().Err(err).Msg("failed") }
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("API Gateway shutting down")
}
