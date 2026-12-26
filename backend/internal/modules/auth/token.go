package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	AccessToken  TokenType = "access_token"
	RefreshToken TokenType = "refresh_token"
)

var ErrInvalidToken = errors.New("invalid token")

type TokenPayload struct {
	Subject         uuid.UUID
	JTI             uuid.UUID
	Type            TokenType
	ExpiresAt       time.Time
	Role            string
	FamilyID        *uuid.UUID
	FamilyStartedAt *time.Time
}

type tokenClaims struct {
	Type            TokenType `json:"type"`
	Role            string    `json:"role,omitempty"`
	FamilyID        string    `json:"family_id,omitempty"`
	FamilyStartedAt string    `json:"family_started_at,omitempty"`

	jwt.RegisteredClaims
}

type TokenConfig struct {
	Secret                string
	Algorithm             string
	Issuer                string
	AccessTokenTTLMinutes int
}

type TokenService struct {
	key       []byte
	algorithm string
	issuer    string
	accessTTL time.Duration
}

func NewTokenService(config TokenConfig) (*TokenService, error) {
	if len(config.Secret) < 32 {
		return nil, fmt.Errorf("JWT secret must be at least 32 bytes")
	}

	if config.Issuer == "" || config.AccessTokenTTLMinutes <= 0 {
		return nil, fmt.Errorf("invalid JWT configuration")
	}

	return &TokenService{
		key:       []byte(config.Secret),
		algorithm: config.Algorithm,
		issuer:    config.Issuer,
		accessTTL: time.Duration(config.AccessTokenTTLMinutes) * time.Minute,
	}, nil
}

func (s *TokenService) AccessTTLSeconds() int64 {
	return int64(s.accessTTL.Seconds())
}

func (s *TokenService) encode(claims tokenClaims) (string, error) {
	token := jwt.NewWithClaims(
		jwt.GetSigningMethod(s.algorithm),
		claims,
	)
	return token.SignedString(s.key)
}

func (s *TokenService) CreateAccessToken(userID uuid.UUID, role string) (string, error) {
	now := time.Now().UTC()

	claims := tokenClaims{
		Type: AccessToken,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ID:        uuid.NewString(),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
		},
	}

	return s.encode(claims)
}
