package users

type UsersHandler struct {
}

func (h *UsersHandler) NewUserHandler() *UsersHandler {
	return &UsersHandler{}
}

// func (h *UsersHandler) RequestHandler(res ) http.HandlerFunc {

// }
