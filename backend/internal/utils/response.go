package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

type JSONResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func RespondWithJSON(res http.ResponseWriter, statusCode int, msg string, data any) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(statusCode)
	if err := json.NewEncoder(res).Encode(JSONResponse{
		Message: msg,
		Data:    data,
	}); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}
