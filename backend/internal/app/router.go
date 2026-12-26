package app

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/modules/health"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	healthHandler := health.NewHealthHandler()
	mux.HandleFunc("/health", healthHandler.HealthCheck)

	return mux
}
