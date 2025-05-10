package middlewares

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/hellodhlyn/ato/internal/servers/authenticators"
)

func AuthenticateUser(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if authorization == "" {
			logger.Error("No access token provided")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		bearerToken := strings.Split(authorization, " ")
		if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
			logger.Error("Invalid authorization header")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		err := authenticators.ValidateUserAccessToken(bearerToken[1])
		if err != nil {
			logger.Error("Failed to validate user access token", "error", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
