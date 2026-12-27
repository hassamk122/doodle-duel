package app

import (
	"log"
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/config"
	"github.com/hassamk122/doodle_duel/internal/middleware"
	"github.com/hassamk122/doodle_duel/internal/modules/auth"
)

func New(cfg *config.Config) *http.Server {
	router := NewRouter()

	loggingMiddleware := middleware.LoggingMiddleware(router)

	_, err := auth.NewTokenService(auth.TokenConfig{
		Secret:                cfg.GetJwtSecret(),
		Algorithm:             cfg.GetJwtAlgorithm(),
		AccessTokenTTLMinutes: cfg.GetAccessTokenTTLMinutes(),
	})
	if err != nil {
		log.Fatalf("Failed to create token service: %v", err)
	}

	server := &http.Server{
		Addr:    ":" + cfg.GetServerPort(),
		Handler: loggingMiddleware,
	}

	return server
}
