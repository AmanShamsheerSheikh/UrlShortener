package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	StoreRefreshToken(ctx context.Context, refreshHash string, userId int64, weeklyExpiry time.Time) error
	ValidateRefreshToken(ctx context.Context, refreshHash string) (int64, time.Time, *time.Time, error)
	InValidateRefreshToken(ctx context.Context, refreshHash string) error
	RotateRefreshToken(ctx context.Context, oldTokenHash string, newTokenHash string, expiresAt time.Time) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	user *User,
) error {

	query := `
		INSERT into users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_email_key" {
		return ErrEmailAlreadyUsed
	}

	return err
}

func (r *PostgresRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*User, error) {

	query := `
		SELECT id, email, password_hash, created_at
		FROM users where email = $1 
	`

	var user User

	err := r.db.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *PostgresRepository) StoreRefreshToken(
	ctx context.Context,
	refreshHash string,
	userId int64,
	weeklyExpiry time.Time,
) error {

	query := `
		INSERT into refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		userId,
		refreshHash,
		weeklyExpiry,
	)

	return err
}

func (r *PostgresRepository) ValidateRefreshToken(
	ctx context.Context,
	refreshHash string,
) (int64, time.Time, *time.Time, error) {

	query := `
		SELECT user_id, expires_at, revoked_at
        FROM refresh_tokens
        WHERE token_hash = $1
	`

	var (
		userId     int64
		expires_at time.Time
		revoked_at *time.Time
	)

	err := r.db.QueryRow(
		ctx,
		query,
		refreshHash,
	).Scan(&userId, &expires_at, &revoked_at)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, time.Time{}, nil, ErrInvalidRefreshToken
		}
		return 0, time.Time{}, nil, err
	}

	return userId, expires_at, revoked_at, err
}

func (r *PostgresRepository) InValidateRefreshToken(
	ctx context.Context,
	refreshHash string,
) error {

	query := `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1
		AND revoked_at IS NULL;
	`

	_, err := r.db.Exec(
		ctx,
		query,
		refreshHash,
	)

	return err
}

func (r *PostgresRepository) RotateRefreshToken(
	ctx context.Context,
	oldTokenHash string,
	newTokenHash string,
	expiresAt time.Time,
) error {

	tx, err := r.db.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var userID int64

	query := `
        UPDATE refresh_tokens
        SET revoked_at = NOW()
        WHERE token_hash = $1
          AND revoked_at IS NULL
          AND expires_at > NOW()
        RETURNING user_id
    `

	err = tx.QueryRow(ctx, query, oldTokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidRefreshToken
		}
		return err
	}

	query = `
        INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
        VALUES ($1, $2, $3)
    `

	_, err = tx.Exec(ctx, query, userID, newTokenHash, expiresAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
