package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	POSTGRES_HOST               string
	POSTGRES_USER               string
	POSTGRES_PASSWORD           string
	POSTGRES_DB                 string
	POSTGRES_PORT               int
	SSL_MODE                    string
	PGBOUNCER_POOL_MODE         string
	PGBOUNCER_MAX_CLIENT_CONN   int
	PGBOUNCER_DEFAULT_POOL_SIZE int
}

func LoadConfig() (Config, error) {
	var config Config

	if err := godotenv.Load(); err != nil {
		slog.Info(".env file not found; using environment variables")
	}

	getRequiredInt := func(key string) (int, error) {
		value := strings.TrimSpace(os.Getenv(key))

		if value == "" {
			return 0, fmt.Errorf("%s is required", key)
		}

		parsed, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("%s must be a valid integer: %w", key, err)
		}

		return parsed, nil
	}

	postgresPort, err := getRequiredInt("POSTGRES_PORT")
	if err != nil {
		return config, err
	}

	if postgresPort < 1 || postgresPort > 65535 {
		return config, errors.New("POSTGRES_PORT must be between 1 and 65535")
	}

	maxClientConn, err := getRequiredInt("PGBOUNCER_MAX_CLIENT_CONN")
	if err != nil {
		return config, err
	}

	if maxClientConn <= 0 {
		return config, errors.New("PGBOUNCER_MAX_CLIENT_CONN must be positive")
	}

	maxPoolSize, err := getRequiredInt("PGBOUNCER_DEFAULT_POOL_SIZE")
	if err != nil {
		return config, err
	}

	if maxPoolSize <= 0 {
		return config, errors.New("PGBOUNCER_DEFAULT_POOL_SIZE must be positive")
	}

	config = Config{
		POSTGRES_HOST:               os.Getenv("POSTGRES_HOST"),
		POSTGRES_USER:               os.Getenv("POSTGRES_USER"),
		POSTGRES_PASSWORD:           os.Getenv("POSTGRES_PASSWORD"),
		POSTGRES_DB:                 os.Getenv("POSTGRES_DB"),
		POSTGRES_PORT:               postgresPort,
		SSL_MODE:                    os.Getenv("SSL_MODE"),
		PGBOUNCER_POOL_MODE:         os.Getenv("PGBOUNCER_POOL_MODE"),
		PGBOUNCER_MAX_CLIENT_CONN:   maxClientConn,
		PGBOUNCER_DEFAULT_POOL_SIZE: maxPoolSize,
	}

	return config, nil
}
