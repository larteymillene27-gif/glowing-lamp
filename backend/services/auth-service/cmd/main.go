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
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/handlers"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/repository"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/auth-service/internal/service"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/config"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/database"
	"github.com/larteymillene27-gif/glowing-lamp/backend/shared/logger"
	mw "github.com/larteymillene27-gif/glowing-lamp/backend/shared/middleware"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load("auth-service")
	cfg.Port = 8085
	logger.Init(cfg.ServiceName, cfg.Environment)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpirationHours)
	authHandler := handlers.NewAuthHandler(authSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.RealIP, mw.RequestLogger, mw.Recovery)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"healthy","service":"auth-service"}`)
	})

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.RefreshToken)
		r.Post("/register", authHandler.RegisterUser)

		r.Group(func(r chi.Router) {
			r.Use(mw.JWTAuth(cfg.JWT.Secret))
			r.Post("/logout", authHandler.Logout)
			r.Get("/me", authHandler.GetCurrentUser)
			r.Put("/password", authHandler.ChangePassword)
			r.Get("/users", authHandler.ListUsers)
			r.Put("/users/{id}/role", authHandler.UpdateUserRole)
		})
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Info().Int("port", cfg.Port).Msg("Auth service starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	shutdownCtx, sc := context.WithTimeout(context.Background(), 30*time.Second)
	defer sc()
	srv.Shutdown(shutdownCtx)
}
