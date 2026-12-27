package refreshtokens

import (
	"context"

	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepo interface {
	WithTx(q *store.Queries) RefreshTokenRepo
	GetByToken(ctx context.Context, token string) (store.GetByTokenRow, error)
	Create(ctx context.Context, arg store.CreateRefreshTokenParams) (store.CreateRefreshTokenRow, error)
	RevokeFamily(ctx context.Context, familyID pgtype.UUID) error
	Revoke(ctx context.Context, id pgtype.UUID) error
	RevokeAllForUser(ctx context.Context, userID pgtype.UUID) error
}

type refreshTokenRepo struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewRefreshTokenRepo(pool *pgxpool.Pool) RefreshTokenRepo {
	return &refreshTokenRepo{
		pool: pool,
		q:    store.New(pool),
	}
}

func (r *refreshTokenRepo) WithTx(q *store.Queries) RefreshTokenRepo {
	if q == nil {
		return r
	}
	return &refreshTokenRepo{
		pool: r.pool,
		q:    q,
	}
}

func (r *refreshTokenRepo) GetByToken(ctx context.Context, token string) (store.GetByTokenRow, error) {
	refreshToken, err := r.q.GetByToken(ctx, token)
	if err != nil {
		return store.GetByTokenRow{}, err
	}
	return refreshToken, nil
}

func (r *refreshTokenRepo) Create(
	ctx context.Context, arg store.CreateRefreshTokenParams) (store.CreateRefreshTokenRow, error) {
	return r.q.CreateRefreshToken(ctx, arg)
}

func (r *refreshTokenRepo) RevokeFamily(ctx context.Context, familyID pgtype.UUID) error {
	return r.q.RevokeFamily(ctx, familyID)
}

func (r *refreshTokenRepo) Revoke(ctx context.Context, id pgtype.UUID) error {
	return r.q.Revoke(ctx, id)
}

func (r *refreshTokenRepo) RevokeAllForUser(ctx context.Context, userID pgtype.UUID) error {
	return r.q.RevokeAllForUser(ctx, userID)
}
