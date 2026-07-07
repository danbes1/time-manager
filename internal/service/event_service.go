package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time-manager/internal/models"
	"time-manager/internal/repository"
)

type EventService struct {
	eventRepo repository.EventRepositoryInterface
	scheduler *NotificationScheduler
}

func NewEventService(er repository.EventRepositoryInterface, ns *NotificationScheduler) *EventService {
	return &EventService{eventRepo: er, scheduler: ns}
}

func (s *EventService) CreateEvent(ctx context.Context, creatorID int, dto models.CreateEventDTO) (*models.Event, error) {
	if dto.EndTime.Before(dto.StartTime) || dto.EndTime.Equal(dto.StartTime) {
		return nil, errors.New("время окончания мероприятия должно быть строго позже времени начала")
	}

	event := &models.Event{
		CreatorID:   creatorID,
		Title:       dto.Title,
		Description: dto.Description,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
	}

	_, err := s.eventRepo.Create(ctx, event, dto.ParticipantEmails)
	if err != nil {
		return nil, fmt.Errorf("failed to save event: %w", err)
	}

	go s.sendInvitations(event, dto.ParticipantEmails)

	s.scheduler.NotifyChan <- *event
	return event, nil
}

func (s *EventService) GetUserSchedule(ctx context.Context, userID int) ([]models.Event, error) {
	return s.eventRepo.GetByUserID(ctx, userID)
}

func (s *EventService) sendInvitations(event *models.Event, emails []string) {
	if len(emails) == 0 {
		return
	}
	log.Printf("[EMAIL] отправка приглашалки на встречу \"%s\" для коллег: %v\n", event.Title, strings.Join(emails, ", "))
}
