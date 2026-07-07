package models

import "time"

type Event struct {
	ID           int           `json:"id"`
	CreatorID    int           `json:"creator_id"`
	Title        string        `json:"title"`
	Description  string        `json:"description,omitempty"`
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	CreatedAt    time.Time     `json:"created_at"`
	Participants []Participant `json:"participants,omitempty"`
}

type Participant struct {
	ID        int       `json:"id"`
	EventID   int       `json:"event_id"`
	UserID    *int      `json:"user_id,omitempty"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateEventDTO struct {
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	StartTime         time.Time `json:"start_time"`
	EndTime           time.Time `json:"end_time"`
	ParticipantEmails []string  `json:"participants"`
}
