package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type userIDContextKeyType struct{}

var userIDKey = userIDContextKeyType{}

type AuthService interface {
	Authenticate(ctx context.Context, username, password string) (uuid.UUID, error)
}

// AuthMiddleware is useful for authentication requests (HTTP basic auth).
// Note: all routes are protected by this middleware.
func AuthMiddleware(auth AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// In production, panic recovery and special error handling
			// would be added at the HTTP server boundary.
			username, password, ok := r.BasicAuth()
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			userID, err := auth.Authenticate(r.Context(), username, password)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))

		})
	}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}
