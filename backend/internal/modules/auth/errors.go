package auth

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

var (
	INVALID_REQUEST_BODY_MSG = "invalid request body"
	USER_ALREADY_EXISTS_MSG  = "user already exists"
)
