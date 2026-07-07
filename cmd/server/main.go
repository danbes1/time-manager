package main

import (
	"context"
	"log"
	"net/http"
	"time"
	"time-manager/internal/config"
	"time-manager/internal/handler"
	"time-manager/internal/repository"
	"time-manager/internal/service"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/cors"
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
	addressBookRepo := repository.NewAddressBookRepository(dbPool)
	eventRepo := repository.NewEventRepository(dbPool)

	notificationScheduler := service.NewNotificationSheduler(eventRepo)
	go notificationScheduler.Start(context.Background())

	vCardSvc := service.NewVCardService()
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	contactSvc := service.NewContactService(contactRepo, vCardSvc)
	eventSvc := service.NewEventService(eventRepo, notificationScheduler)

	authHandler := handler.NewAuthHandler(authSvc)
	addressBookHandler := handler.NewAddressBookHandler(addressBookRepo)
	contactHandler := handler.NewContactHandler(contactSvc, contactRepo)
	carddavHandler := handler.NewCardDAVHandler(userRepo, addressBookRepo, contactRepo, vCardSvc)
	eventHandler := handler.NewEventHandler(eventSvc)

	chi.RegisterMethod("PROPFIND")
	chi.RegisterMethod("REPORT")
	chi.RegisterMethod("PROPPATCH")
	chi.RegisterMethod("MKCOL")

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3090"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PROPFIND", "REPORT", "PROPPATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/carddav", func(cardRouter chi.Router) {
		cardRouter.MethodFunc("PROPFIND", "/address-books/{id}", carddavHandler.ServeAddressBookProp)
		cardRouter.Get("/address-books/{id}/{uid}.vcf}", carddavHandler.ServeContactVCard)
	})

	r.Post("/api/auth/register", authHandler.Register)
	r.Post("/api/auth/login", authHandler.Login)

	r.Group(func(subRouter chi.Router) {
		subRouter.Use(handler.AuthMiddleware(cfg.JWTSecret))

		subRouter.Post("/api/address-books", addressBookHandler.Create)
		subRouter.Get("/api/address-books", addressBookHandler.GetByUserID)

		subRouter.Get("/api/address-books/{id}/contacts", contactHandler.GetByBookID)
		subRouter.Post("/api/address-books/{id}/contacts/import", contactHandler.ImportVCard)

		subRouter.Post("/api/events", eventHandler.Create)
		subRouter.Get("/api/events", eventHandler.GetUserSchedule)
	})

	log.Printf("Сервер запущен на порту %s...", cfg.Port)

	if err := http.ListenAndServe(cfg.Port, r); err != nil {
		log.Fatalf("Ошибка при запуске спервера: %v", err)
	}
}
