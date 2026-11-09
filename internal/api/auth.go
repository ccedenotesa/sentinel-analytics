package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// RequireToken validates that the incoming request has a valid Bearer token.
// Comparison is performed using constant-time comparison on SHA-256 hashes
// to prevent timing attacks and length leakage.
func RequireToken(expectedToken string) func(http.Handler) http.Handler {
	expectedHash := sha256.Sum256([]byte(expectedToken))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const prefix = "Bearer "
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, prefix) {
				w.Header().Set("WWW-Authenticate", "Bearer")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}

			provided := strings.TrimSpace(strings.TrimPrefix(auth, prefix))
			providedHash := sha256.Sum256([]byte(provided))

			if subtle.ConstantTimeCompare(expectedHash[:], providedHash[:]) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
