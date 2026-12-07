package middleware

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

// AuthMiddleware služi kao API Gateway zaštita za validaciju tokena
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Proveravamo da li postoji Authorization zaglavlje
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Nedostaje Authorization zaglavlje", http.StatusUnauthorized)
			return
		}

		// 2. Format mora biti "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			http.Error(w, "Nevalidan format tokena (očekuje se Bearer <token>)", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimSpace(parts[1])

		userID := extractUserIDFromToken(tokenString)
		if userID == "" {
			http.Error(w, "Nevalidan ili istekao token", http.StatusUnauthorized)
			return
		}

		r.Header.Set("X-User-ID", userID)

		next.ServeHTTP(w, r)
	}
}

func extractUserIDFromToken(token string) string {
	// Ako je u pitanju JWT (header.payload.signature), probaj da izvučeš user ID iz payload-a
	parts := strings.Split(token, ".")
	if len(parts) == 3 {
		payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err == nil {
			var claims map[string]interface{}
			if json.Unmarshal(payloadBytes, &claims) == nil {
				for _, key := range []string{"user_id", "userId", "sub", "id"} {
					if val, ok := claims[key].(string); ok && strings.TrimSpace(val) != "" {
						return strings.TrimSpace(val)
					}
				}
			}
		}
	}

	// Fallback ako se kao token prosleđuje direktno ID korisnika
	return token
}
