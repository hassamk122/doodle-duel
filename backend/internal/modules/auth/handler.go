package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/hassamk122/doodle_duel/internal/modules/security"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/hassamk122/doodle_duel/internal/utils/validation"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

type AuthHandler interface {
	Register(res http.ResponseWriter, req *http.Request)
	Login(res http.ResponseWriter, req *http.Request)
	Logout(res http.ResponseWriter, req *http.Request)
	Refresh(res http.ResponseWriter, req *http.Request)
}

type authHandler struct {
	authService  AuthService
	cookieSecure bool
}

func NewAuthHandler(authService AuthService, cookieSecure bool) AuthHandler {
	return &authHandler{
		authService:  authService,
		cookieSecure: cookieSecure,
	}
}

func decodeJSON(res http.ResponseWriter, req *http.Request, dst any) error {
	req.Body = http.MaxBytesReader(res, req.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(req.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (h *authHandler) Register(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var reqBody CreateUserDTO
	if err := decodeJSON(res, req, &reqBody); err != nil {
		utils.RespondWithJSON(res, http.StatusBadRequest, invalidRequestBodyMsg, nil)
		return
	}

	if err := validation.Validate(&reqBody); err != nil {
		validationErrors := validation.FormatErrors(err)
		utils.RespondWithJSON(res, http.StatusBadRequest, invalidRequestBodyMsg, validationErrors)
		return
	}

	registerInfo, err := h.authService.Register(ctx, reqBody)
	if errors.Is(err, ErrUserAlreadyExists) {
		utils.RespondWithJSON(res, http.StatusConflict, userAlreadyExistsMsg, nil)
		return
	}
	if err != nil {
		log.Printf("Registration failed: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error registering user", nil)
		return
	}

	utils.RespondWithJSON(res, http.StatusCreated, "User registered successfully", registerInfo)
}

func (h *authHandler) Login(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var reqBody LoginUserDTO
	if err := decodeJSON(res, req, &reqBody); err != nil {
		utils.RespondWithJSON(res, http.StatusBadRequest, invalidRequestBodyMsg, nil)
		return
	}

	if err := validation.Validate(&reqBody); err != nil {
		validationErrors := validation.FormatErrors(err)
		utils.RespondWithJSON(res, http.StatusBadRequest, invalidRequestBodyMsg, validationErrors)
		return
	}

	tokenPair, err := h.authService.Login(ctx, reqBody)
	if errors.Is(err, ErrInvalidCredentials) {
		utils.RespondWithJSON(res, http.StatusUnauthorized, "Invalid email or password", nil)
		return
	}
	if err != nil {
		log.Printf("Login failed: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error logging in user", nil)
		return
	}

	SetRefreshToken(res, tokenPair, h.cookieSecure)

	utils.RespondWithJSON(res, http.StatusOK, "Login Successful", LoginResponse{
		AccessToken: tokenPair.AccessToken,
		ExpiresIn:   tokenPair.AccessTokenExpiresIn,
	})
}

func (h *authHandler) Logout(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	refreshToken, err := req.Cookie(string(security.RefreshToken))
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			utils.RespondWithJSON(res, http.StatusUnauthorized, "Refresh token not provided", nil)
		default:
			log.Println(err)
			utils.RespondWithJSON(res, http.StatusInternalServerError, "Server error", nil)
		}
		return
	}

	if err := h.authService.Logout(ctx, refreshToken.Value); err != nil {
		log.Printf("Error in logout: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error logging out user", nil)
		return
	}

	ClearRefreshToken(res, h.cookieSecure)

	utils.RespondWithJSON(res, http.StatusOK, "Logout Successful", nil)
}

func (h *authHandler) Refresh(res http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	refreshTokenCookie, err := req.Cookie(string(security.RefreshToken))
	if err != nil {
		switch {
		case errors.Is(err, http.ErrNoCookie):
			utils.RespondWithJSON(res, http.StatusUnauthorized, "Refresh token not provided", nil)
		default:
			log.Println(err)
			utils.RespondWithJSON(res, http.StatusInternalServerError, "Server error", nil)
		}
		return
	}

	tokenPair, err := h.authService.Refresh(ctx, refreshTokenCookie.Value)
	if errors.Is(err, security.ErrInvalidToken) || errors.Is(err, ErrTokenReuse) {
		ClearRefreshToken(res, h.cookieSecure)
		utils.RespondWithJSON(res, http.StatusUnauthorized, "Unauthorized request", nil)
		return
	}
	if err != nil {
		log.Printf("Error in refresh: %v", err)
		utils.RespondWithJSON(res, http.StatusInternalServerError, "Error refreshing token", nil)
		return
	}

	SetRefreshToken(res, tokenPair, h.cookieSecure)

	utils.RespondWithJSON(res, http.StatusOK, "Refresh Successful", LoginResponse{
		AccessToken: tokenPair.AccessToken,
		ExpiresIn:   tokenPair.AccessTokenExpiresIn,
	})
}
