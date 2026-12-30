package security

import (
	"time"

	"github.com/google/uuid"
)

type TokenType string

const (
	AccessToken  TokenType = "access_token"
	RefreshToken TokenType = "refresh_token"
)

type TokenPayload struct {
	Subject         uuid.UUID
	JTI             uuid.UUID
	Type            TokenType
	ExpiresAt       time.Time
	Role            string
	FamilyID        *uuid.UUID
	FamilyStartedAt *time.Time
}
