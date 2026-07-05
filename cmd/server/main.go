package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
	"time-manager/internal/config"
	"time-manager/internal/handler"
	"time-manager/internal/repository"
	"time-manager/internal/service"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Критическая ошибка: не удалось создать пул соединений БД: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("Критическая ошибка: база данных недоступна: %v", err)
	}

	userRepo := repository.NewUserRepository(dbPool)
	// contactRepo := repository.NewContactRepository(dbPool)

	// vCardSvc := service.NewVCardService()
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	// contactSvc := service.NewContactService(contactRepo, vCardSvc)
	authHandler := handler.NewAuthHandler(authSvc)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/api/auth/register", authHandler.Register)
	r.Post("/api/auth/login", authHandler.Login)

	r.Group(func(subRouter chi.Router) {
		subRouter.Use(handler.AuthMiddleware(cfg.JWTSecret))

		subRouter.Get("/api/test1t", func(w http.ResponseWriter, r *http.Request) {
			userID, _ := handler.GetUserIDFromContext(r.Context())
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(fmt.Sprintf(`"status": "ok", "user_id": %d`, userID)))
		})
	})

	log.Printf("Сервер запущен на порту %s...", cfg.Port)

	if err := http.ListenAndServe(cfg.Port, nil); err != nil {
		log.Fatalf("Ошибка при запуске спервера: %v", err)
	}
}
