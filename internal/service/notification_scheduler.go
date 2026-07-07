package service

import (
	"context"
	"log"
	"time"
	"time-manager/internal/models"
	"time-manager/internal/repository"
)

type NotificationScheduler struct {
	eventRepo  repository.EventRepositoryInterface
	NotifyChan chan models.Event
}

func NewNotificationSheduler(er repository.EventRepositoryInterface) *NotificationScheduler {
	return &NotificationScheduler{
		eventRepo:  er,
		NotifyChan: make(chan models.Event, 100),
	}
}

func (s *NotificationScheduler) RecovererFutureEvents() {
	log.Printf("[Recovery] стартуем восстановление таймеров...\n")

	minStartTime := time.Now().UTC().Add(15 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	events, err := s.eventRepo.GetAllFutureEvents(ctx, minStartTime)
	if err != nil {
		log.Printf("[Recovery] Ошибка восстановления таймеров: %v\n", err)
		return
	}

	for _, event := range events {
		s.scheduleNotification(event)
	}
	log.Printf("[Recovery] закончили восстановление таймеров...\n")
}

func (s *NotificationScheduler) Start(ctx context.Context) {
	log.Printf("Планировщик запущен \"фоном\"...\n")

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("Планировщик остановлен...")
			return
		case event := <-s.NotifyChan:
			s.scheduleNotification(event)
		}
	}
}

func (s *NotificationScheduler) scheduleNotification(event models.Event) {
	now := time.Now().UTC()

	notificationTime := event.StartTime.Add(-15 * time.Minute)
	duration := notificationTime.Sub(now)

	if duration <= 0 {
		go s.sendNotification(event)
		return
	}

	time.AfterFunc(duration, func() {
		s.sendNotification(event)
	})
	log.Printf("Запланировано напоминание для встречи «%s» через %v\n", event.Title, duration.Truncate(time.Second))

}

func (s *NotificationScheduler) sendNotification(event models.Event) {
	log.Printf("[NOTIFICATION] Напоминание: Встреча \"%s\"(ID: %d) начнётся через 15 минут(в %s UTC)!\n", event.Title, event.ID, event.StartTime.Format("12:34"))
}
