package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	refreshtokens "github.com/hassamk122/doodle_duel/internal/modules/refresh_tokens"
	users "github.com/hassamk122/doodle_duel/internal/modules/users"
	"github.com/hassamk122/doodle_duel/internal/platform/sql"
	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type AuthService interface {
	Register(ctx context.Context, userDto CreateUserDTO) (RegisterInfo, error)
	Login(ctx context.Context, userDto LoginUserDTO) (TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, refreshToken string) (TokenPair, error)
}

type authService struct {
	userRepo         users.UserRepo
	refreshTokenRepo refreshtokens.RefreshTokenRepo
	tokenService     TokenService
	txRunner         sql.TxRunner
}

func NewAuthService(
	userRepo users.UserRepo,
	refreshTokenRepo refreshtokens.RefreshTokenRepo,
	tokenService TokenService,
	txRunner sql.TxRunner) *authService {
	return &authService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenService:     tokenService,
		txRunner:         txRunner,
	}
}

func (s *authService) Register(ctx context.Context, userDto CreateUserDTO) (RegisterInfo, error) {
	hashedPassword, err := utils.HashPassword(userDto.Password)
	if err != nil {
		return RegisterInfo{}, err
	}

	createdUser, err := s.userRepo.CreateUser(ctx, store.CreateUserParams{
		Username:     userDto.Username,
		Email:        userDto.Email,
		PasswordHash: hashedPassword,
	})

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return RegisterInfo{}, ErrUserAlreadyExists
		}
		return RegisterInfo{}, err
	}

	return RegisterInfo{
		Username:     createdUser.Username,
		Email:        createdUser.Email,
		PasswordHash: []byte(createdUser.PasswordHash),
	}, nil
}

func (s *authService) Login(ctx context.Context, userDto LoginUserDTO) (TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, userDto.Email)
	if err != nil {
		return TokenPair{}, ErrInvalidCredentials
	}

	if !utils.ComparePassword(user.PasswordHash, userDto.Password) {
		return TokenPair{}, ErrInvalidCredentials
	}

	now := time.Now().UTC()
	familyID := pgtype.UUID{Bytes: uuid.New(), Valid: true}

	return s.issuePair(ctx, user, familyID, now)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}

	payload, err := s.tokenService.Decode(refreshToken, RefreshToken)
	if err != nil {
		return nil
	}

	record, err := s.refreshTokenRepo.GetByToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			return nil
		}
		return fmt.Errorf("failed to get refresh token: %w", err)
	}

	if !record.UserID.Valid ||
		!record.FamilyID.Valid ||
		payload.FamilyID == nil ||
		uuid.UUID(record.UserID.Bytes) != payload.Subject ||
		uuid.UUID(record.FamilyID.Bytes) != *payload.FamilyID {
		return nil
	}

	return s.txRunner.RunInTx(ctx, func(q *store.Queries) error {
		if err := s.refreshTokenRepo.WithTx(q).RevokeFamily(ctx, record.FamilyID); err != nil {
			return fmt.Errorf("failed to revoke token family: %w", err)
		}
		return nil
	})
}

// Steps to Refresh
// Decode JWT and validate its signature and expiration.
// Find the database record using the complete JWT.
// Verify that the JWT claims match the database record.
// Detect reuse of an already revoked token.
// Check expiration.
// Retrieve associated user.
// Revoke old token and issue a new pair.
// These operations should eventually be wrapped in one transaction.
func (s *authService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	payload, err := s.tokenService.Decode(refreshToken, RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	record, err := s.refreshTokenRepo.GetByToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			return TokenPair{}, ErrInvalidToken
		}
		return TokenPair{}, fmt.Errorf("failed to get refresh token: %w", err)
	}

	if !record.UserID.Valid ||
		uuid.UUID(record.UserID.Bytes) != payload.Subject ||
		payload.FamilyID == nil || !record.FamilyID.Valid ||
		uuid.UUID(record.FamilyID.Bytes) != *payload.FamilyID ||
		payload.FamilyStartedAt == nil ||
		!record.FamilyStartedAt.Valid ||
		!record.FamilyStartedAt.Time.Equal(*payload.FamilyStartedAt) {

		return TokenPair{}, ErrInvalidToken
	}

	if record.RevokedAt.Valid {
		if err := s.txRunner.RunInTx(ctx, func(q *store.Queries) error {
			if err := s.refreshTokenRepo.WithTx(q).RevokeFamily(ctx, record.FamilyID); err != nil {
				return fmt.Errorf("failed to revoke token family: %w", err)
			}
			return nil
		}); err != nil {
			return TokenPair{}, fmt.Errorf("failed to revoke token family: %w", err)
		}
		return TokenPair{}, ErrTokenReuse
	}

	now := time.Now().UTC()
	if !record.ExpiresAt.Valid || !record.ExpiresAt.Time.After(now) {
		return TokenPair{}, ErrInvalidToken
	}

	user, err := s.userRepo.GetByID(ctx, record.UserID)
	if err != nil {
		return TokenPair{}, fmt.Errorf("failed to get user %w", err)
	}

	if !user.ID.Valid {
		return TokenPair{}, ErrInvalidToken
	}

	var pair TokenPair
	err = s.txRunner.RunInTx(ctx, func(q *store.Queries) error {
		rtRepo := s.refreshTokenRepo.WithTx(q)

		if err := rtRepo.Revoke(ctx, record.ID); err != nil {
			return fmt.Errorf("failed to revoke refresh token: %w", err)
		}

		issued, err := s.issuePair(
			ctx,
			store.GetUserByEmailRow{
				ID:           user.ID,
				Username:     user.Username,
				Email:        user.Email,
				PasswordHash: user.PasswordHash,
			},
			record.FamilyID,
			record.FamilyStartedAt.Time,
		)
		if err != nil {
			return fmt.Errorf("issue token pair: %w", err)
		}

		pair = issued
		return nil
	})
	if err != nil {
		return TokenPair{}, err
	}

	return pair, nil
}

func (s *authService) issuePair(
	ctx context.Context,
	user store.GetUserByEmailRow,
	familyID pgtype.UUID,
	familyStartedAt time.Time) (TokenPair, error) {

	now := time.Now().UTC()
	expiresAt := now.Add(7 * 24 * time.Hour)
	jti := uuid.New()

	_, err := s.refreshTokenRepo.Create(ctx, store.CreateRefreshTokenParams{
		UserID:    user.ID,
		FamilyID:  familyID,
		ExpiresAt: pgtype.Timestamp{Valid: true, Time: expiresAt},
	})
	if err != nil {
		return TokenPair{}, err
	}

	accessToken, err := s.tokenService.CreateAccessToken(
		user.ID.Bytes,
		"ROLE_USER",
	)
	if err != nil {
		return TokenPair{}, err
	}

	refreshToken, err := s.tokenService.CreateRefreshToken(
		user.ID.Bytes,
		jti,
		familyID.Bytes,
		familyStartedAt,
		expiresAt,
	)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresIn:  int(s.tokenService.AccessTTLSeconds()),
		RefreshTokenExpiresAt: expiresAt,
	}, nil
}
