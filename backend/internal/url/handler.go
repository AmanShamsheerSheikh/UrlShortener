package url

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"github.com/AmanShamsheerSheikh/UrlShortener/internal/middleware"
)

const maxBodyBytes = 16 << 10 // 16 KB

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, err error) {
	var e *Error

	if !errors.As(err, &e) {
		slog.Error("Failed to create short URL", "error", err)
		e = ErrInternal
	}

	writeJSON(w, e.Status, ErrorResponse{Error: e.Message})
}

func (h *Handler) CreateShortUrl(w http.ResponseWriter, r *http.Request) {

	var request UrlCreationRequest

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		writeError(w, ErrInvalidBody)
		return
	}

	userId, ok := middleware.GetUserID(r.Context())

	if !ok {
		writeError(w, errors.New("user ID missing from request context"))
		return
	}

	shortCode, err := h.service.CreateShortCode(r.Context(), request, userId)

	if err != nil {
		writeError(w, err)
		return
	}

	baseUrl, exists := os.LookupEnv("BASE_URL")
	if !exists || baseUrl == "" {
		writeError(w, errors.New("BASE_URL is required"))
		return
	}

	shortURL, err := url.JoinPath(baseUrl, shortCode)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, UrlCreationResponse{ShortURL: shortURL})
}

func (h *Handler) GetUrls(w http.ResponseWriter, r *http.Request) {

	userId, ok := middleware.GetUserID(r.Context())

	if !ok {
		writeError(w, errors.New("user ID missing from request context"))
		return
	}

	urls, err := h.service.FetchUserUrls(r.Context(), userId)

	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, urls)

}

func (h *Handler) FetchLongUrl(w http.ResponseWriter, r *http.Request) {

	shortCode := r.PathValue("shortCode")

	longUrl, err := h.service.FetchLongUrl(r.Context(), shortCode)

	if err != nil {
		writeError(w, err)
		return
	}

	http.Redirect(w, r, longUrl, http.StatusFound)
}

func (h *Handler) DeleteUrl(w http.ResponseWriter, r *http.Request) {

	userId, ok := middleware.GetUserID(r.Context())

	if !ok {
		writeError(w, errors.New("user ID missing from request context"))
		return
	}

	var deleteUrl DeleteUrlRequest

	err := json.NewDecoder(r.Body).Decode(&deleteUrl)

	if err != nil {
		writeError(w, ErrInvalidBody)
		return
	}

	err = h.service.DeleteUrl(r.Context(), userId, deleteUrl.ShortCode)

	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "URL deleted successfully",
	})
}
