package users

import (
	"context"

	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo interface {
}

type userRepo struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewUserRepo(pool *pgxpool.Pool) UserRepo {
	return &userRepo{
		pool: pool,
		q:    store.New(pool),
	}
}

func (r *userRepo) CreateUser(ctx context.Context, arg store.CreateUserParams) (store.CreateUserRow, error) {
	user, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return store.CreateUserRow{}, err
	}

	return user, nil
}
