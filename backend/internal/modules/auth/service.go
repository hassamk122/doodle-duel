package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	refreshtokens "github.com/hassamk122/doodle_duel/internal/modules/refresh_tokens"
	"github.com/hassamk122/doodle_duel/internal/modules/security"
	"github.com/hassamk122/doodle_duel/internal/modules/users"
	"github.com/hassamk122/doodle_duel/internal/platform/sql"
	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	refreshTokenTTL = 7 * 24 * time.Hour
	maxSessionTTL   = 30 * 24 * time.Hour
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
	tokenService     *security.TokenService
	txRunner         sql.TxRunner
}

func NewAuthService(
	userRepo users.UserRepo,
	refreshTokenRepo refreshtokens.RefreshTokenRepo,
	tokenService *security.TokenService,
	txRunner sql.TxRunner,
) AuthService {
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
		Username: createdUser.Username,
		Email:    createdUser.Email,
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

	familyStartedAt := time.Now().UTC().Truncate(time.Microsecond)
	familyID := pgtype.UUID{Bytes: uuid.New(), Valid: true}

	return s.issuePair(ctx, s.refreshTokenRepo, user.ID, familyID, familyStartedAt)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}

	payload, err := s.tokenService.Decode(refreshToken, security.RefreshToken)
	if err != nil {
		return nil
	}

	tokenHash := security.HashToken(refreshToken)
	return s.txRunner.RunInTx(ctx, func(q *store.Queries) error {
		rtRepo := s.refreshTokenRepo.WithTx(q)

		record, err := rtRepo.GetByToken(ctx, tokenHash)
		if err != nil {
			if errors.Is(err, refreshtokens.ErrNotFound) {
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

		if err := rtRepo.RevokeFamily(ctx, record.FamilyID); err != nil {
			return fmt.Errorf("failed to revoke token family: %w", err)
		}
		return nil
	})
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	payload, err := s.tokenService.Decode(refreshToken, security.RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	tokenHash := security.HashToken(refreshToken)
	var pair TokenPair
	var reuseDetected bool

	err = s.txRunner.RunInTx(ctx, func(q *store.Queries) error {
		rtRepo := s.refreshTokenRepo.WithTx(q)

		record, err := rtRepo.GetByToken(ctx, tokenHash)
		if err != nil {
			if errors.Is(err, refreshtokens.ErrNotFound) {
				return security.ErrInvalidToken
			}
			return fmt.Errorf("failed to get refresh token: %w", err)
		}

		if !record.UserID.Valid ||
			uuid.UUID(record.UserID.Bytes) != payload.Subject ||
			payload.FamilyID == nil || !record.FamilyID.Valid ||
			uuid.UUID(record.FamilyID.Bytes) != *payload.FamilyID ||
			payload.FamilyStartedAt == nil ||
			!record.FamilyStartedAt.Valid ||
			!record.FamilyStartedAt.Time.UTC().Truncate(time.Microsecond).Equal(payload.FamilyStartedAt.UTC().Truncate(time.Microsecond)) {
			return security.ErrInvalidToken
		}

		if record.RevokedAt.Valid {
			if err := rtRepo.RevokeFamily(ctx, record.FamilyID); err != nil {
				return fmt.Errorf("failed to revoke token family: %w", err)
			}
			reuseDetected = true
			return nil // Commit the family revocation before returning ErrTokenReuse.
		}

		now := time.Now().UTC()
		if !record.ExpiresAt.Valid || !record.ExpiresAt.Time.After(now) {
			return security.ErrInvalidToken
		}

		user, err := s.userRepo.WithTx(q).GetByID(ctx, record.UserID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}
		if !user.ID.Valid {
			return security.ErrInvalidToken
		}

		rowsAffected, err := rtRepo.Revoke(ctx, record.ID)
		if err != nil {
			return fmt.Errorf("failed to revoke refresh token: %w", err)
		}
		if rowsAffected == 0 {
			if err := rtRepo.RevokeFamily(ctx, record.FamilyID); err != nil {
				return fmt.Errorf("failed to revoke token family: %w", err)
			}
			reuseDetected = true
			return nil
		}

		issued, err := s.issuePair(ctx, rtRepo, user.ID, record.FamilyID, record.FamilyStartedAt.Time)
		if err != nil {
			return fmt.Errorf("issue token pair: %w", err)
		}

		pair = issued
		return nil
	})
	if err != nil {
		return TokenPair{}, err
	}
	if reuseDetected {
		return TokenPair{}, ErrTokenReuse
	}

	return pair, nil
}

func (s *authService) issuePair(
	ctx context.Context,
	rtRepo refreshtokens.RefreshTokenRepo,
	userID pgtype.UUID,
	familyID pgtype.UUID,
	familyStartedAt time.Time,
) (TokenPair, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	startedAt := familyStartedAt.UTC().Truncate(time.Microsecond)
	expiresAt := now.Add(refreshTokenTTL)
	maxExpiresAt := startedAt.Add(maxSessionTTL)
	if expiresAt.After(maxExpiresAt) {
		expiresAt = maxExpiresAt
	}
	if !expiresAt.After(now) {
		return TokenPair{}, security.ErrInvalidToken
	}

	jti := uuid.New()

	accessToken, err := s.tokenService.CreateAccessToken(userID.Bytes, "ROLE_USER")
	if err != nil {
		return TokenPair{}, err
	}

	refreshToken, err := s.tokenService.CreateRefreshToken(
		userID.Bytes,
		jti,
		familyID.Bytes,
		startedAt,
		expiresAt,
	)
	if err != nil {
		return TokenPair{}, err
	}

	_, err = rtRepo.Create(ctx, store.CreateRefreshTokenParams{
		UserID:          userID,
		Token:           security.HashToken(refreshToken),
		FamilyID:        familyID,
		FamilyStartedAt: pgtype.Timestamp{Valid: true, Time: startedAt},
		ExpiresAt:       pgtype.Timestamp{Valid: true, Time: expiresAt},
	})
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
