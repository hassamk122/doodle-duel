package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hassamk122/doodle_duel/internal/config"
	"github.com/hassamk122/doodle_duel/internal/middleware"
	"github.com/hassamk122/doodle_duel/internal/modules/auth"
	refreshtokens "github.com/hassamk122/doodle_duel/internal/modules/refresh_tokens"
	"github.com/hassamk122/doodle_duel/internal/modules/security"
	"github.com/hassamk122/doodle_duel/internal/modules/users"
	"github.com/hassamk122/doodle_duel/internal/platform/sql"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(ctx context.Context, cfg *config.Config) (*http.Server, *pgxpool.Pool, error) {
	db, err := config.ConnectToDatabase(ctx, cfg.GetDatabaseUrl())
	if err != nil {
		return nil, nil, fmt.Errorf("connect to database: %w", err)
	}

	userRepo := users.NewUserRepo(db)
	refreshTokenRepo := refreshtokens.NewRefreshTokenRepo(db)

	tokenService, err := security.NewTokenService(security.TokenConfig{
		Secret:                cfg.GetJwtSecret(),
		Algorithm:             cfg.GetJwtAlgorithm(),
		AccessTokenTTLMinutes: cfg.GetAccessTokenTTLMinutes(),
		Issuer:                cfg.GetJwtIssuer(),
	})
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("create token service: %w", err)
	}

	txRunner := sql.NewPgTxRunner(db)

	authService := auth.NewAuthService(userRepo, refreshTokenRepo, tokenService, txRunner)
	userService := users.NewUserService(userRepo)
	router := NewRouter(authService, tokenService, userService, cfg.GetCookieSecure())

	loggingMiddleware := middleware.LoggingMiddleware(router)

	server := &http.Server{
		Addr:              ":" + cfg.GetServerPort(),
		Handler:           loggingMiddleware,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return server, db, nil
}
