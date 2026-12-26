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

	fmt.Printf("Loaded config: %+v\n", cfg)

	poolConfig, err := pgxpool.ParseConfig("")

	if err != nil {
		return nil, fmt.Errorf("failed to create base config: %w", err)
	}

	poolConfig.ConnConfig.Host = cfg.POSTGRES_HOST
	poolConfig.ConnConfig.Port = uint16(cfg.POSTGRES_PORT)
	poolConfig.ConnConfig.User = cfg.POSTGRES_USER
	poolConfig.ConnConfig.Password = cfg.POSTGRES_PASSWORD
	poolConfig.ConnConfig.Database = cfg.POSTGRES_DB

	switch cfg.SSL_MODE {
	case "disable", "":
		poolConfig.ConnConfig.TLSConfig = nil
	case "require":
		poolConfig.ConnConfig.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	case "verify-full":
		poolConfig.ConnConfig.TLSConfig = &tls.Config{ServerName: cfg.POSTGRES_HOST}
	default:
		return nil, fmt.Errorf("unsupported sslmode: %s", cfg.SSL_MODE)
	}

	poolConfig.MaxConns = int32(cfg.PGBOUNCER_MAX_CLIENT_CONN)
	poolConfig.MinConns = int32(cfg.PGBOUNCER_DEFAULT_POOL_SIZE)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
