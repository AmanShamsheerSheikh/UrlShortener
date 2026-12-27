package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	SSLMode          string
	PoolMode         string
	MaxClientConn    int
	DefaultPoolSize  int
	JWTSecret        string
}

// loader reads env vars and remembers every error.
type loader struct {
	errs []error
}

func (l *loader) str(key string) string {
	v := os.Getenv(key)
	if v == "" {
		l.errs = append(l.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

func (l *loader) int(key string) int {
	v := l.str(key)
	if v == "" {
		return 0 // already recorded as missing
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s must be a number, got %q", key, v))
	}
	return n
}

func LoadConfig() (Config, error) {
	// .env is optional: in production the variables are set directly.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	var l loader
	cfg := Config{
		PostgresHost:     l.str("POSTGRES_HOST"),
		PostgresPort:     l.int("POSTGRES_PORT"),
		PostgresUser:     l.str("POSTGRES_USER"),
		PostgresPassword: l.str("POSTGRES_PASSWORD"),
		PostgresDB:       l.str("POSTGRES_DB"),
		SSLMode:          os.Getenv("SSL_MODE"),            // optional
		PoolMode:         os.Getenv("PGBOUNCER_POOL_MODE"), // optional
		MaxClientConn:    l.int("PGBOUNCER_MAX_CLIENT_CONN"),
		DefaultPoolSize:  l.int("PGBOUNCER_DEFAULT_POOL_SIZE"),
		JWTSecret:        l.str("JWT_SECRET"),
	}

	if err := errors.Join(l.errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
