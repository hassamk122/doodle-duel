package app

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/config"
)

func New(cfg *config.Config) *http.Server {
	router := NewRouter()

	server := &http.Server{
		Addr:    ":" + cfg.GetServerPort(),
		Handler: router,
	}

	return server
}
