package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	notificationScheduler.RecovererFutureEvents()

	schedulerCtx, schedulerCancel := context.WithCancel(context.Background())

	go notificationScheduler.Start(schedulerCtx)

	emailSvc := service.NewEmailService(*cfg)
	vCardSvc := service.NewVCardService()
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	contactSvc := service.NewContactService(contactRepo, vCardSvc)
	eventSvc := service.NewEventService(eventRepo, notificationScheduler, emailSvc)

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
		cardRouter.MethodFunc("REPORT", "/address-books/{id}", carddavHandler.HandleAddressBookReport)
		cardRouter.MethodFunc("PROPFIND", "/address-books/{id}", carddavHandler.ServeAddressBookProp)
		cardRouter.Get("/address-books/{id}/{uid}.vcf}", carddavHandler.ServeContactVCard)
		cardRouter.Put("/address-books/{id}/{uid}.vcf", carddavHandler.HandlePutContact)
		cardRouter.Delete("/address-books/{id}/{uid}.vcf", carddavHandler.HandleDeleteContact)
	})

	r.Post("/api/auth/register", authHandler.Register)
	r.Post("/api/auth/login", authHandler.Login)

	r.Group(func(subRouter chi.Router) {
		subRouter.Use(handler.AuthMiddleware(cfg.JWTSecret))

		subRouter.Post("/api/address-books", addressBookHandler.Create)
		subRouter.Get("/api/address-books", addressBookHandler.GetByUserID)

		subRouter.Get("/api/contacts", contactHandler.GetAllUserContacts)

		subRouter.Get("/api/address-books/{id}/contacts", contactHandler.GetByBookID)
		subRouter.Post("/api/address-books/{id}/contacts/import", contactHandler.ImportVCard)

		subRouter.Post("/api/events", eventHandler.Create)
		subRouter.Get("/api/events", eventHandler.GetUserSchedule)
	})

	log.Printf("Сервер запущен на порту %s...", cfg.Port)

	srv := &http.Server{
		Addr:    cfg.Port,
		Handler: r,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Критическая ошибка сервера: %v", err)
		}
	}()

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	sig := <-stopChan
	log.Printf("Пу пу пуууу.... Получен системный сигнал [%v]. Запущена процедура плавного отключения...", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Ошибка при принудительной остановке\n")
	}

	schedulerCancel()
	// time.Sleep(1 * time.Second)
	// dbPool.Close()

	log.Printf("Завершение работы... Пока.\n")

}
