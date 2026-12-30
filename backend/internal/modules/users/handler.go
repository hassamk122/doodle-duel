package users

import (
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/middleware"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
)

type UsersHandler interface {
	GetProfile(res http.ResponseWriter, req *http.Request)
}

type usersHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) UsersHandler {
	return &usersHandler{userService: userService}
}

func (h *usersHandler) GetProfile(res http.ResponseWriter, req *http.Request) {
	claims, ok := middleware.UserClaimsFromContext(req.Context())
	if !ok {
		utils.RespondWithJSON(res, http.StatusUnauthorized, "Unauthorized request", nil)
		return
	}

	user_id := pgtype.UUID{
		Bytes: claims.Subject,
		Valid: true,
	}

	user, err := h.userService.GetProfileFromClaims(req.Context(), user_id)
	if err != nil {
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	utils.RespondWithJSON(res, http.StatusOK, "Profile", user)
}
