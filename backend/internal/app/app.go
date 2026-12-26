package app

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/config"
	"github.com/hassamk122/doodle_duel/internal/middleware"
)

func New(cfg *config.Config) *http.Server {
	router := NewRouter()

	loggingMiddleware := middleware.LoggingMiddleware(router)

	server := &http.Server{
		Addr:    ":" + cfg.GetServerPort(),
		Handler: loggingMiddleware,
	}

	return server
}
