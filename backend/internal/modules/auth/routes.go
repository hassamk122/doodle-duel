package auth

import (
	"net/http"
)

func SetupAuthRoutes(mux *http.ServeMux, authHandler AuthHandler) {

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.HandleFunc("POST /auth/logout", authHandler.Logout)
	mux.HandleFunc("POST /auth/refresh", authHandler.Refresh)
}
