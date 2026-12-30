package config

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Config struct {
	serverPort            string
	databaseUrl           string
	jwtSecret             string
	jwtAlgorithm          string
	jwtIssuer             string
	accessTokenTTLMinutes int
	cookieSecure          bool
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	ttlStr := os.Getenv("ACCESS_TOKEN_TTL")
	accessTokenTTL, err := strconv.Atoi(ttlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL %q: %w", ttlStr, err)
	}
	if accessTokenTTL <= 0 {
		return nil, fmt.Errorf("ACCESS_TOKEN_TTL must be positive, got %d", accessTokenTTL)
	}

	cookieSecure := false
	if raw := os.Getenv("COOKIE_SECURE"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid COOKIE_SECURE %q: %w", raw, err)
		}
		cookieSecure = parsed
	}

	cfg := &Config{
		serverPort:            os.Getenv("SERVER_PORT"),
		databaseUrl:           os.Getenv("DATABASE_URL"),
		jwtSecret:             os.Getenv("JWT_SECRET"),
		jwtAlgorithm:          os.Getenv("JWT_ALGORITHM"),
		jwtIssuer:             os.Getenv("JWT_ISSUER"),
		accessTokenTTLMinutes: accessTokenTTL,
		cookieSecure:          cookieSecure,
	}

	if cfg.serverPort == "" || cfg.databaseUrl == "" ||
		cfg.jwtSecret == "" || cfg.jwtAlgorithm == "" || cfg.jwtIssuer == "" {
		return nil, fmt.Errorf("missing required environment variables")
	}

	return cfg, nil
}

func (c *Config) GetServerPort() string         { return c.serverPort }
func (c *Config) GetDatabaseUrl() string        { return c.databaseUrl }
func (c *Config) GetJwtSecret() string          { return c.jwtSecret }
func (c *Config) GetJwtAlgorithm() string       { return c.jwtAlgorithm }
func (c *Config) GetAccessTokenTTLMinutes() int { return c.accessTokenTTLMinutes }
func (c *Config) GetJwtIssuer() string          { return c.jwtIssuer }
func (c *Config) GetCookieSecure() bool         { return c.cookieSecure }

func ConnectToDatabase(ctx context.Context, dbUrl string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Successfully connected to database")

	return db, nil
}
