package models

import "time"

type AddressBook struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	SyncToken   string    `json:"sync_token"`
	CreatedAt   time.Time `json:"created_at"`
}
