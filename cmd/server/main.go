package main

import (
	"context"
	"log"
	"net/http"
	"time"
	"time-manager/internal/config"
	"time-manager/internal/repository"
	"time-manager/internal/service"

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
	contactRepo := repository.NewContactRepository(dbPool)

	vCardSvc := service.NewVCardService()
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	contactSvc := service.NewContactService(contactRepo, vCardSvc)

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok", "message": "Сервер запущен."}`))
	})

	log.Printf("Сервер запущен на порту %s...", cfg.Port)

	if err := http.ListenAndServe(cfg.Port, nil); err != nil {
		log.Fatalf("Ошибка при запуске спервера: %v", err)
	}
}
