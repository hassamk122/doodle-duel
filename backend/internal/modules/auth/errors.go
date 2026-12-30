package auth

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenReuse         = errors.New("refresh token reuse detected")
)

const (
	invalidRequestBodyMsg = "invalid request body"
	userAlreadyExistsMsg  = "user already exists"
)
