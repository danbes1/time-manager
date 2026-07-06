package service

import (
	"context"
	"log"
	"time"
	"time-manager/internal/repository"
)

type NotificationScheduler struct {
	eventRepo repository.EventRepositoryInterface
}

func NewNotificationSheduler(er repository.EventRepositoryInterface) *NotificationScheduler {
	return &NotificationScheduler{eventRepo: er}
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
		case <-ticker.C:
			s.checkAndNotify()
		}
	}
}

func (s *NotificationScheduler) checkAndNotify() {
	now := time.Now().UTC()
	targetTimeFrom := now.Add(14 * time.Minute)
	targetTimeTo := now.Add(15 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	events, err := s.eventRepo.GetUpcomingEvents(ctx, targetTimeFrom, targetTimeTo)
	if err != nil {
		log.Printf("Ошибка в планировщике при чтении бд: %w", err)
		return
	}

	for _, event := range events {
		log.Printf("[NOTIFICATION] Напоминание: Встреча \"%s\"(ID: %d) начнётся через 15 минут(в %s UTC)!\n", event.Title, event.ID, event.StartTime.Format("12:34"))
	}

}
