package repository

import (
	"context"
	"fmt"
	"time-manager/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ContactRepositoryInterface interface {
	Create(ctx context.Context, contact *models.Contact) (int, error)
	GetByID(ctx context.Context, id int) (*models.Contact, error)
	GetByBookID(ctx context.Context, bookID int) ([]models.Contact, error)
	GetAllByUserID(ctx context.Context, userID int) ([]models.Contact, error)
}

type ContactRepository struct {
	db *pgxpool.Pool
}

func NewContactRepository(dbPool *pgxpool.Pool) *ContactRepository {
	return &ContactRepository{db: dbPool}
}

func (r *ContactRepository) Create(ctx context.Context, c *models.Contact) (int, error) {
	query := `
		INSERT INTO contacts (
			address_book_id, first_name, last_name, phone, email, company, uid, vcard_data, etag, updated_at, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	var id int
	err := r.db.QueryRow(ctx, query,
		c.AddressBookID, c.FirstName, c.LastName, c.Phone, c.Email, c.Company, c.UID, c.VCardData, c.ETag, c.UpdatedAt, c.CreatedAt,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("failed to insert contact: %w", err)
	}

	c.ID = id

	return id, nil
}

func (r *ContactRepository) GetByID(ctx context.Context, id int) (*models.Contact, error) {
	q := `
		SELECT id, address_book_id, first_name, last_name, phone, email, company, uid, vcard_data, etag, updated_at, created_at
		FROM contacts
		WHERE id = $1
	`
	var c models.Contact

	err := r.db.QueryRow(ctx, q, id).Scan(
		&c.ID, &c.AddressBookID, &c.FirstName, &c.LastName, &c.Phone, &c.Email, &c.Company, &c.UID, &c.VCardData, &c.ETag, &c.UpdatedAt, &c.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get contact by id (%w)", err)
	}

	return &c, nil
}

func (r *ContactRepository) GetByBookID(ctx context.Context, bookID int) ([]models.Contact, error) {
	q := `
		SELECT id, address_book_id, first_name, last_name, phone, email, company, uid, vcard_data, etag, updated_at, created_at
		FROM contacts
		WHERE address_book_id = $1
		ORDER BY first_name, last_name
	`

	rows, err := r.db.Query(ctx, q, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts by book id: %w", err)
	}
	defer rows.Close()

	var contacts []models.Contact

	for rows.Next() {
		var c models.Contact
		err := rows.Scan(
			&c.ID, &c.AddressBookID, &c.FirstName, &c.LastName, &c.Phone, &c.Email, &c.Company, &c.UID, &c.VCardData, &c.ETag, &c.UpdatedAt, &c.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan contact row: %w", err)
		}
		contacts = append(contacts, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return contacts, nil
}

func (r *ContactRepository) GetAllByUserID(ctx context.Context, userID int) ([]models.Contact, error) {
	query := `
		SELECT c.id, c.address_book_id, c.first_name, c.last_name, c.phone, c.email, c.company, c.uid, c.vcard_data, c.etag, c.updated_at, c.created_at
		FROM contacts c
		JOIN address_books ab ON c.address_book_id = ab.id
		WHERE ab.user_id = $1
		ORDER BY c.first_name, c.last_name
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query all user contacts: %w", err)
	}
	defer rows.Close()

	var contacts []models.Contact

	for rows.Next() {
		var c models.Contact

		err := rows.Scan(&c.ID, &c.AddressBookID, &c.FirstName, &c.LastName, &c.Phone, &c.Email, &c.Company, &c.UID, &c.VCardData, &c.ETag, &c.UpdatedAt, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact row: %w", err)
		}

		contacts = append(contacts, c)
	}

	return contacts, nil
}
