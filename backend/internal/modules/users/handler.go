package users

import (
	"encoding/json"
	"net/http"
)

type UsersHandler struct {
}

func (h *UsersHandler) NewUserHandler() *UsersHandler {
	return &UsersHandler{}
}

func (h *UsersHandler) RequestHandler() http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
		res.Header().Set("Content-Type", "application/json")
		msg := map[string]string{
			"message": "Users Handler",
		}

		json.NewEncoder(res).Encode(msg)
	}
}
