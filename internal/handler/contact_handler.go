package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time-manager/internal/repository"
	"time-manager/internal/service"

	"github.com/go-chi/chi"
)

type ContactHandler struct {
	contactSvc  *service.ContactService
	contactRepo repository.ContactRepositoryInterface
}

func NewContactHandler(cs *service.ContactService, cr repository.ContactRepositoryInterface) *ContactHandler {
	return &ContactHandler{contactSvc: cs, contactRepo: cr}
}

func (h *ContactHandler) ImportVCard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookIDStr := chi.URLParam(r, "id")
	bookID, err := strconv.Atoi(bookIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "неверный ID адресной книги"})
		return
	}

	id, err := h.contactSvc.ImportFromVCard(r.Context(), bookID, r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id, "message": "контакт успешно импортирован"})
}

func (h *ContactHandler) GetByBookID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	bookIDStr := chi.URLParam(r, "id")
	bookID, err := strconv.Atoi(bookIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	contacts, err := h.contactRepo.GetByBookID(r.Context(), bookID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(contacts)
}

func (h *ContactHandler) GetAllUserContacts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	contacts, err := h.contactRepo.GetAllByUserID(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(contacts)
}
