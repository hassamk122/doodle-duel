package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	refreshtokens "github.com/hassamk122/doodle_duel/internal/modules/refresh_tokens"
	users "github.com/hassamk122/doodle_duel/internal/modules/users"
	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type AuthService interface {
	Register(ctx context.Context, userDto CreateUserDTO) (RegisterInfo, error)
	Login(ctx context.Context, userDto LoginUserDTO) (TokenPair, error)
}

type authService struct {
	userRepo         users.UserRepo
	refreshTokenRepo refreshtokens.RefreshTokenRepo
	tokenService     TokenService
}

func NewAuthService(
	userRepo users.UserRepo,
	refreshTokenRepo refreshtokens.RefreshTokenRepo,
	tokenService TokenService) *authService {
	return &authService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenService:     tokenService,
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
