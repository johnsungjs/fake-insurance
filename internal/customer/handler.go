package customer

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type CreateCustomerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateCustomerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}

	customer := &Customer{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.service.Create(r.Context(), customer); err != nil {
		if errors.Is(err, ErrEmailAlreadyUsed) {
			http.Error(
				w,
				"email already used",
				http.StatusConflict,
			)
			return
		}

		http.Error(w, "failed to create customer", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(customer)
}

func (h *Handler) FindByID(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "invalid customer id", http.StatusBadRequest)
		return
	}

	customer, err := h.service.FindByID(r.Context(), id)

	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			http.Error(w, "customer not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to find customer", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content_type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(customer)
}
