package service

import (
	"context"
	"errors"
	"fmt"
	"time-manager/internal/models"
	"time-manager/internal/repository"
)

type EventService struct {
	eventRepo repository.EventRepositoryInterface
}

func NewEventService(er repository.EventRepositoryInterface) *EventService {
	return &EventService{eventRepo: er}
}

func (s *EventService) CreateEvent(ctx context.Context, creatorID int, dto models.CreateEventDTO) (*models.Event, error) {
	if dto.EndTime.Before(dto.StartTime) || dto.EndTime.Equal(dto.StartTime) {
		return nil, errors.New("время окончания мероприятия должно быть строго позже времени начала")
	}
	hasConflict, err := s.eventRepo.HasConflict(ctx, creatorID, dto.StartTime, dto.EndTime)
	if err != nil {
		return nil, err
	}

	if hasConflict {
		return nil, errors.New("Конфликт в расписании: у вас уже запланировано другое мероприятие на это время")
	}

	event := &models.Event{
		CreatorID:   creatorID,
		Title:       dto.Title,
		Description: dto.Description,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
	}

	_, err = s.eventRepo.Create(ctx, event, dto.ParticipantEmails)
	if err != nil {
		return nil, fmt.Errorf("failed to save event: %w", err)
	}

	return event, nil
}

func (s *EventService) GetUserSchedule(ctx context.Context, userID int) ([]models.Event, error) {
	return s.eventRepo.GetByUserID(ctx, userID)
}
