package middlewares

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/servers/authenticators"
	"github.com/jackc/pgx/v5/pgxpool"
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

func BasicAuthAPI(next http.Handler, logger *slog.Logger, pool *pgxpool.Pool, scope string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, password, ok := r.BasicAuth()
		if !ok {
			logger.Error("No basic auth provided")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		err := authenticators.ValidateAPICredential(r.Context(), db.New(pool), password, scope)
		if err != nil {
			logger.Error("Failed to validate API credential", "error", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
