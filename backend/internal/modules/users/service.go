package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type UserService interface {
	GetProfileFromClaims(ctx context.Context, id pgtype.UUID) (UserProfile, error)
}

type userService struct {
	userRepo UserRepo
}

func NewUserService(userRepo UserRepo) *userService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetProfileFromClaims(ctx context.Context, id pgtype.UUID) (UserProfile, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return UserProfile{}, err
	}
	return UserProfile{
		ID:       user.ID.String(),
		Email:    user.Email,
		Username: user.Username,
	}, nil
}
