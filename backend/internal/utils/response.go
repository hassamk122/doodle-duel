package utils

import (
	"encoding/json"
	"net/http"
)

type JSONResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func RespondWithJSON(res http.ResponseWriter, statusCode int, msg string, data any) {
	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(statusCode)
	json.NewEncoder(res).Encode(JSONResponse{
		Message: msg,
		Data:    data,
	})
}
