package handler

import (
	"encoding/json"
	"net/http"
	"time-manager/internal/models"
	"time-manager/internal/repository"

	"github.com/google/uuid"
)

type AddressBookHandler struct {
	repo repository.AddressBookRepositoryInterface
}

func NewAddressBookHandler(r repository.AddressBookRepositoryInterface) *AddressBookHandler {
	return &AddressBookHandler{repo: r}
}

func (h *AddressBookHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON"})
		return
	}

	book := &models.AddressBook{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		SyncToken:   "initial_" + uuid.New().String(),
	}

	_, err := h.repo.Create(r.Context(), book)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

func (h *AddressBookHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, _ := GetUserIDFromContext(r.Context())

	books, err := h.repo.GetByUserID(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(books)
}
