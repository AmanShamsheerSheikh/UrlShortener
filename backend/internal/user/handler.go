package user

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: *service,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {

	var req RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.service.Register(r.Context(), req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}

	authToken, refreshToken, err := h.service.Login(r.Context(), req)

	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"access_token":  authToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
	})
}

func (h *Handler) RefreshAuthToken(w http.ResponseWriter, r *http.Request) {

	var req RefreshTokenRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}

	newAuthToken, refreshToken, err := h.service.RefreshAuthToken(r.Context(), req)

	if err != nil {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"access_token":  newAuthToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {

	var req LogoutRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}

	err = h.service.Logout(r.Context(), req)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Logged out successfully",
	})
}
