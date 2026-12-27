package health

import "net/http"

func SetupHealthRoutes(mux *http.ServeMux, healthHandler *HealthHandler) {
	mux.HandleFunc("GET/health", healthHandler.HealthCheck)
}
