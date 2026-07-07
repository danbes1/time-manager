package models

import "time"

type Contact struct {
	ID            int       `json:"id"`
	AddressBookID int       `json:"address_book_id"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Phone         string    `json:"phone"`
	Email         string    `json:"email"`
	Company       string    `json:"company"`
	UID           string    `json:"uid"`
	VCardData     string    `json:"vcard_data"`
	ETag          string    `json:"etag"`
	UpdatedAt     time.Time `json:"updated_at"`
	CreatedAt     time.Time `json:"created_at"`
}
