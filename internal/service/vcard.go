package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"time"
	"time-manager/internal/models"

	"github.com/emersion/go-vcard"
	"github.com/google/uuid"
)

type VCardService struct{}

func NewVCardService() *VCardService {
	return &VCardService{}
}

func (s *VCardService) ParseVCard(r io.Reader) (*models.Contact, error) {
	var buf bytes.Buffer

	teeReader := io.TeeReader(r, &buf)

	dec := vcard.NewDecoder(teeReader)
	card, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("failed to decode vcard: %w", err)
	}

	nameField := card.Name()
	if nameField == nil || (nameField.GivenName == "" && nameField.FamilyName == "") {
		fn := card.Value(vcard.FieldFormattedName)
		if fn == "" {
			return nil, errors.New("Контакт должен содержать имя (поля N или FN обязательны)")
		}
		nameField = &vcard.Name{GivenName: fn}
	}

	var phone string
	if telFields := card.Values(vcard.FieldTelephone); len(telFields) > 0 {
		phone = telFields[0]
	}

	var email string
	if emailField := card.Values(vcard.FieldEmail); len(emailField) > 0 {
		email = emailField[0]
	}

	company := card.Value(vcard.FieldOrganization)

	uid := card.Value(vcard.FieldUID)
	if uid == "" {
		uid = uuid.New().String()
	}

	etag := uuid.New().String()

	return &models.Contact{
		FirstName: nameField.GivenName,
		LastName:  nameField.FamilyName,
		Phone:     phone,
		Email:     email,
		Company:   company,
		UID:       uid,
		VCardData: buf.String(),
		ETag:      etag,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}, nil
}
