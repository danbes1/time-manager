package repository

import (
	"context"
	"fmt"
	"time-manager/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AddressBookRepositoryInterface interface {
	Create(ctx context.Context, book *models.AddressBook) (int, error)
	GetByUserID(ctx context.Context, userID int) ([]models.AddressBook, error)
	UpdateSyncToken(ctx context.Context, bookID int, newToken string) error
	GetByID(ctx context.Context, bookID int) (*models.AddressBook, error)
}

type AddressBookRepository struct {
	db *pgxpool.Pool
}

func NewAddressBookRepository(dbPool *pgxpool.Pool) *AddressBookRepository {
	return &AddressBookRepository{db: dbPool}
}

func (r *AddressBookRepository) Create(ctx context.Context, b *models.AddressBook) (int, error) {
	query := `
		INSERT INTO address_books (user_id, name, description, sync_token)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var id int
	err := r.db.QueryRow(ctx, query, b.UserID, b.Name, b.Description, b.SyncToken).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create address book: %w", err)
	}

	b.ID = id
	return id, nil
}

func (r *AddressBookRepository) GetByUserID(ctx context.Context, userID int) ([]models.AddressBook, error) {
	query := `
		SELECT id, user_id, name, description, sync_token, created_at
		FROM address_books WHERE user_id = $1
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query address books: %w", err)
	}
	defer rows.Close()

	var books []models.AddressBook
	for rows.Next() {
		var b models.AddressBook
		err := rows.Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.SyncToken, &b.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan address book row: %w", err)
		}
		books = append(books, b)
	}
	return books, nil
}

func (r *AddressBookRepository) UpdateSyncToken(ctx context.Context, bookID int, newToken string) error {
	query := `UPDATE address_books SET sync_token = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, newToken, bookID)
	return err
}

func (r *AddressBookRepository) GetByID(ctx context.Context, bookID int) (*models.AddressBook, error) {
	query := `SELECT id, user_id, name, description, sync_token, created_at FROM address_books WHERE id = $1`
	var b models.AddressBook
	err := r.db.QueryRow(ctx, query, bookID).Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.SyncToken, &b.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get address book by id: %w", err)
	}
	return &b, nil
}
