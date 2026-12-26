package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/AmanShamsheerSheikh/UrlShortener/internal/auth"
)

type contextKey string

const userIDKey contextKey = "userID"

func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}

func LoginMiddleware(next http.Handler, jwtService *auth.JWTService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			http.Error(w, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {

			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}

		token := strings.TrimSpace(parts[1])

		if token == "" {
			http.Error(w, "Token is missing", http.StatusUnauthorized)
			return
		}

		userID, err := jwtService.ValidateAccessToken(token)

		if err != nil {
			http.Error(w, "Unathorized User", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
