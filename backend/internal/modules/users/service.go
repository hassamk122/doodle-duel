package users

import (
	"context"
	"errors"

	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/hassamk122/doodle_duel/internal/utils"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserService interface{}

type userService struct {
	userRepo UserRepo
}

func NewUserService(userRepo UserRepo) *userService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) Register(ctx context.Context, userDto CreateUserDTO) (RegisterInfo, error) {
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

func (s *userService) Login(ctx context.Context, userDto LoginUserDTO) (TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, userDto.Email)
	if err != nil {
		return TokenPair{}, ErrInvalidCredentials
	}

	if correct := utils.ComparePassword(user.PasswordHash, userDto.Password); !correct {
		return TokenPair{}, ErrInvalidCredentials
	}

	// now := time.Now()

	return TokenPair{}, nil
}
