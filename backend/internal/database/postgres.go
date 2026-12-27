package database

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/AmanShamsheerSheikh/UrlShortener/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreatePostgresPool(ctx context.Context) (*pgxpool.Pool, error) {

	cfg, err := config.LoadConfig()

	if err != nil {
		fmt.Println("Error in loading config: ", err)
		return nil, err
	}

	poolConfig, err := pgxpool.ParseConfig("")

	if err != nil {
		return nil, fmt.Errorf("failed to create base config: %w", err)
	}

	poolConfig.ConnConfig.Host = cfg.PostgresHost
	poolConfig.ConnConfig.Port = uint16(cfg.PostgresPort)
	poolConfig.ConnConfig.User = cfg.PostgresUser
	poolConfig.ConnConfig.Password = cfg.PostgresPassword
	poolConfig.ConnConfig.Database = cfg.PostgresDB

	switch cfg.SSLMode {
	case "disable", "":
		poolConfig.ConnConfig.TLSConfig = nil
	case "verify-full":
		poolConfig.ConnConfig.TLSConfig = &tls.Config{ServerName: cfg.PostgresHost}
	default:
		return nil, fmt.Errorf("unsupported sslmode: %s", cfg.SSLMode)
	}

	poolConfig.MaxConns = int32(cfg.MaxClientConn)
	poolConfig.MinConns = int32(cfg.DefaultPoolSize)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
