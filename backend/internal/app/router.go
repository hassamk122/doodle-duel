package app

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/modules/auth"
	"github.com/hassamk122/doodle_duel/internal/modules/health"
)

func NewRouter(authService auth.AuthService) http.Handler {
	mux := http.NewServeMux()

	healthHandler := health.NewHealthHandler()
	authHandler := auth.NewAuthHandler(authService)

	health.SetupHealthRoutes(mux, healthHandler)
	auth.SetupAuthRoutes(mux, authHandler)

	return mux
}
