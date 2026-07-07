package service

import (
	"context"
	"fmt"
	"io"
	"time-manager/internal/repository"
)

type ContactService struct {
	contactRepo repository.ContactRepositoryInterface
	vcardSvc    *VCardService
}

func NewContactService(cr repository.ContactRepositoryInterface, vs *VCardService) *ContactService {
	return &ContactService{
		contactRepo: cr,
		vcardSvc:    vs,
	}
}

func (s *ContactService) ImportFromVCard(ctx context.Context, addressBookID int, r io.Reader) (int, error) {
	contact, err := s.vcardSvc.ParseVCard(r)
	if err != nil {
		return 0, fmt.Errorf("contact parsing failed: %w", err)
	}
	contact.AddressBookID = addressBookID

	id, err := s.contactRepo.Create(ctx, contact)
	if err != nil {
		return 0, fmt.Errorf("contact saving failed: %w", err)
	}

	return id, nil
}
