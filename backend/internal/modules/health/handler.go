package health

import (
	"encoding/json"
	"net/http"
)

type healthHandler struct{}

func NewHealthHandler() *healthHandler {
	return &healthHandler{}
}

func (h *healthHandler) HealthCheck(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")
	msg := map[string]string{
		"message": "Server is running",
	}

	json.NewEncoder(res).Encode(msg)
}
