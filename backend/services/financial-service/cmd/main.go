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
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/database"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	mw "github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	sharedmodels "github.com/larteymillene27-gif/glowing-lamp/backend/shared/models"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("financial-service")
	cfg.Port = 8083
	logger.Init(cfg.ServiceName, cfg.Environment)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Database)
	if err != nil { log.Fatal().Err(err).Msg("db connect failed") }
	defer pool.Close()
	_ = pool

	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.RealIP, mw.RequestLogger, mw.Recovery)
	r.Use(chimw.Timeout(60*time.Second))
	r.Use(cors.Handler(cors.Options{AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET","POST","PUT","DELETE","OPTIONS"}, AllowedHeaders: []string{"Accept","Authorization","Content-Type"}, AllowCredentials: true}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"healthy","service":"financial-service"}`)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(mw.JWTAuth(cfg.JWT.Secret))
		r.Route("/accounts", func(r chi.Router) {
			r.Get("/", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, []interface{}{}) })
			r.Post("/", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusCreated, map[string]string{"message": "account created"}) })
		})
		r.Route("/journal-entries", func(r chi.Router) {
			r.Get("/", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, []interface{}{}) })
			r.Post("/", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusCreated, map[string]string{"message": "journal entry created"}) })
			r.Post("/{id}/post", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "entry posted"}) })
			r.Post("/{id}/reverse", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"message": "entry reversed"}) })
		})
		r.Route("/reconciliation", func(r chi.Router) {
			r.Get("/daily", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, []interface{}{}) })
			r.Post("/daily", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusCreated, map[string]string{"message": "reconciliation created"}) })
		})
		r.Route("/reports", func(r chi.Router) {
			r.Get("/pnl", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"report": "profit_and_loss"}) })
			r.Get("/balance-sheet", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"report": "balance_sheet"}) })
			r.Get("/tax-summary", func(w http.ResponseWriter, r *http.Request) { sharedmodels.RespondJSON(w, http.StatusOK, map[string]string{"report": "tax_summary"}) })
		})
	})

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: r}
	go func() {
		log.Info().Int("port", cfg.Port).Msg("Financial service starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatal().Err(err).Msg("failed") }
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, sc := context.WithTimeout(context.Background(), 30*time.Second)
	defer sc()
	srv.Shutdown(shutdownCtx)
}
