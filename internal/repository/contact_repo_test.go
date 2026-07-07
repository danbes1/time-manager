package repository

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"time-manager/internal/config"
	"time-manager/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func init() {
	_, b, _, _ := runtime.Caller(0)
	basepath := filepath.Dir(b)
	_ = godotenv.Load(filepath.Join(basepath, "../../.env"))
}

func connectTestDB(t *testing.T) *pgxpool.Pool {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("Не удалось подключиться к тестовой БД: %v", err)
	}

	return pool
}

func prepareTestDependencies(ctx context.Context, t *testing.T, tx pgx.Tx) (int, int) {
	var userID int

	testEmail := fmt.Sprintf("test_%d@example.com", time.Now().UnixNano())

	err := tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ('Test User', $1, 'hash')
		RETURNING id
	`, testEmail).Scan(&userID)

	if err != nil {
		t.Fatalf("Не удалось создать тестового пользователя: %v", err)
	}

	var bookID int = 0
	err = tx.QueryRow(ctx, `INSERT INTO address_books (user_id, name, sync_token)
	VALUES ($1, 'Test Book', 'token_123')
	RETURNING id`, userID).Scan(&bookID)

	if err != nil {
		t.Fatalf("Не удалось создать тестовую адресную книгу: %v", err)
	}

	return userID, bookID
}

func TestContactRepository_CreateAndGet(t *testing.T) {
	dbPool := connectTestDB(t)
	defer dbPool.Close()

	ctx := context.Background()

	tx, err := dbPool.Begin(ctx)
	if err != nil {
		t.Fatalf("Ну удалось открыть транзакцию: %v", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, bookID := prepareTestDependencies(ctx, t, tx)

	queryInsert := `
		INSERT INTO contacts (
			address_book_id, first_name, last_name, phone, email, company, uid, vcard_data, etag, updated_at, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	testContact := &models.Contact{
		AddressBookID: bookID,
		FirstName:     "Алексей",
		LastName:      "Петров",
		Phone:         "+79110001122",
		Email:         "alex@example.com",
		Company:       "Яндекс",
		UID:           "uuid-unique-12345",
		VCardData:     "BEGIN:VCARD...",
		ETag:          "etag-v1",
		UpdatedAt:     time.Now().UTC().Truncate(time.Microsecond),
		CreatedAt:     time.Now().UTC().Truncate(time.Microsecond),
	}

	var contactID int
	err = tx.QueryRow(ctx, queryInsert,
		testContact.AddressBookID, testContact.FirstName, testContact.LastName, testContact.Phone, testContact.Email, testContact.Company, testContact.UID, testContact.VCardData, testContact.ETag, testContact.UpdatedAt, testContact.CreatedAt,
	).Scan(&contactID)

	if err != nil {
		t.Fatalf("Ошибка выполнения INSERT в транзакции: %v", err)
	}

	querySelect := `
		SELECT id, address_book_id, first_name, last_name, phone, email, company, uid, vcard_data, etag, updated_at, created_at
		FROM contacts WHERE id = $1
	`
	var savedContact models.Contact
	err = tx.QueryRow(ctx, querySelect, contactID).Scan(
		&savedContact.ID, &savedContact.AddressBookID, &savedContact.FirstName, &savedContact.LastName, &savedContact.Phone, &savedContact.Email, &savedContact.Company, &savedContact.UID, &savedContact.VCardData, &savedContact.ETag, &savedContact.UpdatedAt, &savedContact.CreatedAt,
	)

	if err != nil {
		t.Fatalf("Ошибка выполнения SELECT в транзакции: %v", err)
	}

	if savedContact.FirstName != testContact.FirstName {
		t.Errorf("Данные искажены. Ожидалось %s, получено %s", testContact.FirstName, savedContact.FirstName)
	}
}
