package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Config struct {
	serverPort            string
	databaseUrl           string
	jwtSecret             string
	jwtAlgorithm          string
	jwtIssuer             string
	accessTokenTTLMinutes int
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	accessTokenTTL, err := strconv.Atoi(os.Getenv("ACCESS_TOKEN_TTL"))
	if err != nil {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL %w: ", err)
	}

	return &Config{
		serverPort:            os.Getenv("SERVER_PORT"),
		databaseUrl:           os.Getenv("DATABASE_URL"),
		jwtSecret:             os.Getenv("JWT_SECRET"),
		jwtAlgorithm:          os.Getenv("JWT_ALGORITHM"),
		jwtIssuer:             os.Getenv("JWT_ISSUER"),
		accessTokenTTLMinutes: accessTokenTTL,
	}, nil
}

func (c *Config) GetServerPort() string {
	return c.serverPort
}

func (c *Config) GetDatabaseUrl() string {
	return c.databaseUrl
}

func (c *Config) GetJwtSecret() string {
	return c.jwtSecret
}

func (c *Config) GetJwtAlgorithm() string {
	return c.jwtAlgorithm
}

func (c *Config) GetAccessTokenTTLMinutes() int {
	return c.accessTokenTTLMinutes
}

func (c *Config) GetJwtIssuer() string {
	return c.jwtIssuer
}

func ConnectToDatabase(ctx context.Context, dbUrl string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, dbUrl)

	if err != nil {
		return nil, fmt.Errorf("Unable to connect to database: %v\n", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("Unable to ping database: %v\n", err)
	}

	log.Println("Successfully connected to database")

	return db, nil
}
