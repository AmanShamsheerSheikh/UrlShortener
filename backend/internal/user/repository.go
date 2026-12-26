package user

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, user User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	StoreRefreshToken(ctx context.Context, refreshHash string, userId int64, weeklyExpiry time.Time) error
	ValidateRefreshToken(ctx context.Context, refreshHash string) (int64, time.Time, *time.Time, error)
	InValidateRefreshToken(ctx context.Context, refreshHash string) error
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
	user User,
) error {

	query := `
		INSERT into users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt)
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
		if err.Error() == "no rows in result set" {
			return nil, nil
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
		return userId, time.Time{}, nil, err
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
