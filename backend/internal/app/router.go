package app

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/modules/auth"
	"github.com/hassamk122/doodle_duel/internal/modules/health"
	"github.com/hassamk122/doodle_duel/internal/modules/security"
	"github.com/hassamk122/doodle_duel/internal/modules/users"
)

func NewRouter(
	authService auth.AuthService,
	tokenService *security.TokenService,
	userService users.UserService,
	cookieSecure bool,
) http.Handler {
	mux := http.NewServeMux()

	healthHandler := health.NewHealthHandler()
	authHandler := auth.NewAuthHandler(authService, cookieSecure)
	userHandler := users.NewUserHandler(userService)

	health.SetupHealthRoutes(mux, healthHandler)
	auth.SetupAuthRoutes(mux, authHandler)
	users.SetupUserRoutes(mux, userHandler, tokenService)

	return mux
}
