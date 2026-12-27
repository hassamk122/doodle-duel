package users

import (
	"context"

	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo interface {
	WithTx(q *store.Queries) UserRepo
	CreateUser(ctx context.Context, arg store.CreateUserParams) (store.CreateUserRow, error)
	GetByUsername(ctx context.Context, username string) (store.GetUserByUsernameRow, error)
	GetByID(ctx context.Context, user_id pgtype.UUID) (store.GetUserByIDRow, error)
	GetByEmail(ctx context.Context, email string) (store.GetUserByEmailRow, error)
	GetByGoogleSub(ctx context.Context, google_sub pgtype.Text) (store.GetUserByGoogleSubRow, error)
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

func (r *userRepo) WithTx(q *store.Queries) UserRepo {
	if q == nil {
		return r
	}
	return &userRepo{
		pool: r.pool,
		q:    q,
	}
}

func (r *userRepo) CreateUser(ctx context.Context, arg store.CreateUserParams) (store.CreateUserRow, error) {
	user, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return store.CreateUserRow{}, err
	}

	return user, nil
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (store.GetUserByUsernameRow, error) {
	user, err := r.q.GetUserByUsername(ctx, username)
	if err != nil {
		return store.GetUserByUsernameRow{}, err
	}
	return user, nil
}

func (r *userRepo) GetByID(ctx context.Context, user_id pgtype.UUID) (store.GetUserByIDRow, error) {
	user, err := r.q.GetUserByID(ctx, user_id)
	if err != nil {
		return store.GetUserByIDRow{}, err
	}
	return user, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (store.GetUserByEmailRow, error) {
	user, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return store.GetUserByEmailRow{}, err
	}
	return user, nil
}

func (r *userRepo) GetByGoogleSub(ctx context.Context, google_sub pgtype.Text) (store.GetUserByGoogleSubRow, error) {
	user, err := r.q.GetUserByGoogleSub(ctx, google_sub)
	if err != nil {
		return store.GetUserByGoogleSubRow{}, err
	}
	return user, nil
}
