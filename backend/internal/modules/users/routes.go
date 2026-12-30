package users

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/middleware"
	"github.com/hassamk122/doodle_duel/internal/modules/security"
)

func SetupUserRoutes(mux *http.ServeMux, userHandler UsersHandler, tokenService *security.TokenService) {
	authMiddleware := middleware.AuthMiddleware(tokenService)
	mux.Handle("GET /profile", authMiddleware(http.HandlerFunc(userHandler.GetProfile)))
}
