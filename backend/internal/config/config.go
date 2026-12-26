package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type Config struct {
	serverPort         string
	databaseUrl        string
	refreshTokenSecret []byte
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	return &Config{
		serverPort:         os.Getenv("SERVER_PORT"),
		databaseUrl:        os.Getenv("DATABASE_URL"),
		refreshTokenSecret: []byte(os.Getenv("REFRESH_TOKEN_SECRET")),
	}, nil
}

func (c *Config) GetServerPort() string {
	return c.serverPort
}

func (c *Config) GetDatabaseUrl() string {
	return c.databaseUrl
}

func (c *Config) GetRefreshTokenSecret() []byte {
	return c.refreshTokenSecret
}

func ConnectToDatabase(dbUrl string) *sql.DB {
	db, err := sql.Open("postgres", dbUrl)

	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	log.Println("Successfully connected to database")

	return db
}
