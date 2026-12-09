package middleware

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-web/internal/auth"

	"github.com/redis/go-redis/v9"
)

func writeAPIError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// AuthenticateAPI sama dengan Authenticate, tetapi menjawab JSON 401
// (bukan redirect HTML) agar bisa dipakai klien non-browser.
func (m *AuthMiddleware) AuthenticateAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			writeAPIError(w, http.StatusUnauthorized, "belum login")
			return
		}

		session, err := m.SessionRepository.FindByID(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				writeAPIError(w, http.StatusUnauthorized, "sesi tidak valid atau kedaluwarsa")
				return
			}

			m.Log.WithError(err).Error("failed to find session")
			writeAPIError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
			return
		}

		ctx := auth.WithUserID(r.Context(), session.UserID)
		ctx = auth.WithRole(ctx, session.Role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}