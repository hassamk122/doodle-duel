package auth

import (
	"net/http"
	"time"
)

func SetRefreshToken(res http.ResponseWriter, pair TokenPair) {
	remaining := pair.RefreshTokenExpiresAt.Sub(time.Now().UTC())
	maxAge := max(0, int(remaining.Seconds()))

	http.SetCookie(res, &http.Cookie{
		Name:     string(RefreshToken),
		Value:    pair.RefreshToken,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   false,
		Path:     "/auth",
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearRefreshToken(res http.ResponseWriter) {
	http.SetCookie(res, &http.Cookie{
		Name:     string(RefreshToken),
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
		Path:     "/auth",
		SameSite: http.SameSiteLaxMode,
	})
}
