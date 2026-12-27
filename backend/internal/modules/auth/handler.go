package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/hassamk122/doodle_duel/internal/utils/validation"
)

type AuthHandler interface {
	Register(res http.ResponseWriter, req *http.Request)
	Login(res http.ResponseWriter, req *http.Request)
}

type authHandler struct {
	authService AuthService
}

func NewAuthHandler(authService AuthService) *authHandler {
	return &authHandler{authService: authService}
}

func (h *authHandler) Register(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var reqBody CreateUserDTO
	if err := json.NewDecoder(req.Body).Decode(&reqBody); err != nil {
		utils.RespondWithJSON(res, http.StatusBadRequest, INVALID_REQUEST_BODY_MSG, nil)
	}

	if err := validation.Validate(&reqBody); err != nil {
		validationErrors := validation.FormatErrors(err)
		utils.RespondWithJSON(res, http.StatusBadRequest, INVALID_REQUEST_BODY_MSG, validationErrors)
	}

	registerInfo, err := h.authService.Register(ctx, reqBody)

	if errors.Is(err, ErrUserAlreadyExists) {
		utils.RespondWithJSON(res, http.StatusConflict, USER_ALREADY_EXISTS_MSG, nil)
	}

	if err != nil {
		log.Printf("Registration failed: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error registering user", nil)
	}

	utils.RespondWithJSON(res, http.StatusCreated, "User registered successfully", registerInfo)
}

func (h *authHandler) Login(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var reqBody LoginUserDTO
	if err := json.NewDecoder(req.Body).Decode(&reqBody); err != nil {
		utils.RespondWithJSON(res, http.StatusBadRequest, INVALID_REQUEST_BODY_MSG, nil)
	}

	if err := validation.Validate(&reqBody); err != nil {
		validationErrors := validation.FormatErrors(err)
		utils.RespondWithJSON(res, http.StatusBadRequest, INVALID_REQUEST_BODY_MSG, validationErrors)
	}

	tokenPair, err := h.authService.Login(ctx, reqBody)
	if errors.Is(err, ErrInvalidCredentials) {
		utils.RespondWithJSON(res, http.StatusBadRequest, "Invalid email or password", nil)
		return
	}
	if err != nil {
		log.Printf("Login failed: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error logging in user", nil)
	}

	SetRefreshToken(res, tokenPair)

	utils.RespondWithJSON(res, http.StatusOK, "Login Successful", LoginResponse{
		AccessToken: tokenPair.AccessToken,
		ExpiresIn:   tokenPair.AccessTokenExpiresIn,
	})
}
