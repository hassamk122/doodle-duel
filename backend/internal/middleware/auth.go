package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/hassamk122/doodle_duel/internal/modules/security"
	"github.com/hassamk122/doodle_duel/internal/utils"
)

type ContextKey string

const userClaimsKey ContextKey = "claims"

type TokenDecoder interface {
	Decode(rawToken string, expected security.TokenType) (*security.TokenPayload, error)
}

func AuthMiddleware(tokenService TokenDecoder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			authHeader := req.Header.Get("Authorization")

			if authHeader == "" {
				utils.RespondWithJSON(res, http.StatusUnauthorized, "No authorization header provided", nil)
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				utils.RespondWithJSON(res, http.StatusUnauthorized, "Invalid authorization header", nil)
				return
			}

			payload, err := tokenService.Decode(parts[1], security.AccessToken)
			if err != nil {
				utils.RespondWithJSON(res, http.StatusUnauthorized, "Invalid or expired token", nil)
				return
			}

			ctx := context.WithValue(req.Context(), userClaimsKey, payload)
			next.ServeHTTP(res, req.WithContext(ctx))
		})
	}
}

func UserClaimsFromContext(ctx context.Context) (*security.TokenPayload, bool) {
	payload, ok := ctx.Value(userClaimsKey).(*security.TokenPayload)
	return payload, ok
}
