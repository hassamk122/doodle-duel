package security

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("invalid token")

var allowedAlgorithms = map[string]bool{
	"HS256": true,
	"HS384": true,
	"HS512": true,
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
	key           []byte
	algorithm     string
	signingMethod jwt.SigningMethod
	issuer        string
	accessTTL     time.Duration
}

func NewTokenService(config TokenConfig) (*TokenService, error) {
	if len(config.Secret) < 32 {
		return nil, fmt.Errorf("JWT secret must be at least 32 bytes")
	}

	if config.Issuer == "" || config.AccessTokenTTLMinutes <= 0 {
		return nil, fmt.Errorf("invalid JWT configuration")
	}

	if !allowedAlgorithms[config.Algorithm] {
		return nil, fmt.Errorf("unsupported JWT algorithm: %q", config.Algorithm)
	}

	method := jwt.GetSigningMethod(config.Algorithm)
	if method == nil {
		return nil, fmt.Errorf("signing method not found for algorithm: %q", config.Algorithm)
	}

	return &TokenService{
		key:           []byte(config.Secret),
		algorithm:     config.Algorithm,
		signingMethod: method,
		issuer:        config.Issuer,
		accessTTL:     time.Duration(config.AccessTokenTTLMinutes) * time.Minute,
	}, nil
}

func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func (s *TokenService) AccessTTLSeconds() int64 {
	return int64(s.accessTTL.Seconds())
}

func (s *TokenService) encode(claims tokenClaims) (string, error) {
	token := jwt.NewWithClaims(s.signingMethod, claims)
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
		FamilyStartedAt: familyStartedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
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
