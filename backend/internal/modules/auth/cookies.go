package auth

import (
	"net/http"
	"time"

	"github.com/hassamk122/doodle_duel/internal/modules/security"
)

func SetRefreshToken(res http.ResponseWriter, pair TokenPair, secure bool) {
	remaining := pair.RefreshTokenExpiresAt.Sub(time.Now().UTC())
	maxAge := max(0, int(remaining.Seconds()))

	http.SetCookie(res, &http.Cookie{
		Name:     string(security.RefreshToken),
		Value:    pair.RefreshToken,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		Path:     "/auth",
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearRefreshToken(res http.ResponseWriter, secure bool) {
	http.SetCookie(res, &http.Cookie{
		Name:     string(security.RefreshToken),
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		Path:     "/auth",
		SameSite: http.SameSiteLaxMode,
	})
}
