package repository

import (
	"context"
	"fmt"
	"time"
	"time-manager/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepositoryInterface interface {
	HasConflict(ctx context.Context, userID int, startTime, endTime time.Time) (bool, error)
	Create(ctx context.Context, event *models.Event, participantEmails []string) (int, error)
	GetByUserID(ctx context.Context, userID int) ([]models.Event, error)
	GetUpcomingEvents(ctx context.Context, from, to time.Time) ([]models.Event, error)
	GetAllFutureEvents(ctx context.Context, minStartTime time.Time) ([]models.Event, error)
}

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(dbPool *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: dbPool}
}

func (r *EventRepository) HasConflict(ctx context.Context, userID int, startTime, endTime time.Time) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM events
			WHERE creator_id = $1 
				AND start_time < $3
				AND end_time > $2
		)
	`
	var conflict bool

	err := r.db.QueryRow(ctx, query, userID, startTime, endTime).Scan(&conflict)
	if err != nil {
		return false, fmt.Errorf("failed to check shedule conflict: %w", err)
	}
	return conflict, nil
}

func (r *EventRepository) Create(ctx context.Context, e *models.Event, participantEmails []string) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queryEvent := `
		INSERT INTO events (creator_id, title, description, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err = r.db.QueryRow(ctx, queryEvent, e.CreatorID, e.Title, e.Description, e.StartTime, e.EndTime).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("failed insert event into tx: %w", err)
	}

	queryParticipant := `
		INSERT INTO event_participants (event_id, email, user_id)
		VALUES ($1, $2, (SELECT id FROM users WHERE email = $3))
		ON CONFLICT (event_id, email) DO NOTHING
	`
	for _, email := range participantEmails {
		_, err := tx.Exec(ctx, queryParticipant, e.ID, email, email)
		if err != nil {
			return 0, fmt.Errorf("failed to insert participant %s into tx: %w", email, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit event transaction: %w", err)
	}

	return e.ID, nil
}

func (r *EventRepository) GetByUserID(ctx context.Context, userID int) ([]models.Event, error) {
	query := `
		SELECT DISTINCT e.id, e.creator_id, e.title, e.description, e.start_time, e.end_time, e.created_at
		FROM events e
		LEFT JOIN event_participants ep ON e.id = ep.event_id
		WHERE e.creator_id = $1 
			OR ep.email = (SELECT email FROM users WHERE id = $1)
		ORDER BY e.start_time
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query user events: %w", err)
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		err := rows.Scan(&e.ID, &e.CreatorID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}
		events = append(events, e)
	}
	return events, nil
}

func (r *EventRepository) GetUpcomingEvents(ctx context.Context, from, to time.Time) ([]models.Event, error) {
	query := `
		SELECT id, creator_id, title, start_time, end_time, created_at
		FROM events
		WHERE start_time >= $1 AND start_time <= $2
	`
	rows, err := r.db.Query(ctx, query, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		err := rows.Scan(&e.ID, &e.CreatorID, &e.Title, &e.StartTime, &e.EndTime, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, nil
}

func (r *EventRepository) GetAllFutureEvents(ctx context.Context, minStartTime time.Time) ([]models.Event, error) {
	query := `
		SELECT id, creator_id, title, description, start_time, end_time, created_at
		FROM events
		WHERE start_time > $1
		ORDER BY start_time ASC
	`
	rows, err := r.db.Query(ctx, query, minStartTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		err := rows.Scan(&e.ID, &e.CreatorID, &e.Title, &e.Description, &e.StartTime, &e.EndTime, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}
