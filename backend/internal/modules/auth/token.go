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

func (s *TokenService) CreateRefreshToken(
	userID uuid.UUID,
	jti uuid.UUID,
	familyID uuid.UUID,
	familyStartedAt time.Time,
	expiresAt time.Time) (string, error) {

	now := time.Now().UTC()

	claims := tokenClaims{
		Type:            RefreshToken,
		FamilyID:        familyID.String(),
		FamilyStartedAt: familyStartedAt.UTC().Format(time.RFC3339Nano),

		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ID:        jti.String(),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	return s.encode(claims)
}

func (s *TokenService) Decode(rawToken string, expected TokenType) (*TokenPayload, error) {
	claims := &tokenClaims{}

	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != s.algorithm {
				return nil, ErrInvalidToken
			}
			return s.key, nil
		},
		jwt.WithValidMethods([]string{s.algorithm}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.Subject == "" || claims.ID == "" || claims.Type != expected ||
		(expected != AccessToken && expected != RefreshToken) {
		return nil, ErrInvalidToken
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, ErrInvalidToken
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	payload := &TokenPayload{
		Subject:   userID,
		JTI:       jti,
		Type:      claims.Type,
		ExpiresAt: claims.ExpiresAt.Time,
		Role:      claims.Role,
	}

	if expected == RefreshToken {
		if claims.FamilyID == "" || claims.FamilyStartedAt == "" {
			return nil, ErrInvalidToken
		}

		familyID, err := uuid.Parse(claims.FamilyID)
		if err != nil {
			return nil, ErrInvalidToken
		}

		familyStartedAt, err := time.Parse(time.RFC3339Nano, claims.FamilyStartedAt)
		if err != nil {
			return nil, ErrInvalidToken
		}

		payload.FamilyID = &familyID
		payload.FamilyStartedAt = &familyStartedAt
	}

	return payload, nil
}
