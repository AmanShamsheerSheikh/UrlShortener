package url

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	LongURLPresent(ctx context.Context, userID int64, longURL string) (bool, error)
	StoreShortCode(ctx context.Context, id int64, userId int64, longUrl string, shortCode string) error
	GetNextId(ctx context.Context) (int64, error)
	Fetchurls(ctx context.Context, userId int64) ([]UrlFetchResponse, error)
	FetchLongUrl(ctx context.Context, shortCode string) (string, error)
	DeleteUrl(ctx context.Context, userId int64, shortCode string) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) LongURLPresent(
	ctx context.Context,
	userID int64,
	longURL string,
) (bool, error) {

	query := `
        SELECT EXISTS (
            SELECT 1
            FROM urls
            WHERE user_id = $1
            AND long_url = $2
        )
    `

	var exists bool

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		longURL,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("check whether URL exists: %w", err)
	}

	return exists, nil
}

func (repo *PostgresRepository) GetNextId(
	ctx context.Context,
) (int64, error) {

	query := `
		SELECT nextval(
			pg_get_serial_sequence('urls', 'id')
		)
	`

	var id int64

	err := repo.db.QueryRow(
		ctx,
		query,
	).Scan(&id)

	return id, err
}

func (repo *PostgresRepository) StoreShortCode(
	ctx context.Context,
	id int64,
	userId int64,
	longUrl string,
	shortCode string,
) error {

	query := `
		INSERT into urls (id, user_id, long_url, short_code)
		OVERRIDING SYSTEM VALUE
		VALUES ($1, $2, $3, $4)
	`

	_, err := repo.db.Exec(
		ctx,
		query,
		id,
		userId,
		longUrl,
		shortCode,
	)

	return err
}

func (repo *PostgresRepository) Fetchurls(
	ctx context.Context,
	userId int64,
) ([]UrlFetchResponse, error) {

	query := `
		SELECT id, user_id, long_url, short_code, created_at
		FROM urls
		WHERE user_id = $1
		ORDER BY id DESC
	`

	urls := make([]UrlFetchResponse, 0)

	rows, err := repo.db.Query(
		ctx,
		query,
		userId,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var u UrlFetchResponse
		if err := rows.Scan(&u.ID, &u.UserId, &u.Longurl, &u.ShortCode, &u.CreateAt); err != nil {
			return nil, err
		}
		urls = append(urls, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}

func (repo *PostgresRepository) FetchLongUrl(
	ctx context.Context,
	shortCode string,
) (string, error) {

	query := `
		SELECT long_url from urls
		WHERE short_code = $1
	`

	var longUrl string

	err := repo.db.QueryRow(
		ctx,
		query,
		shortCode,
	).Scan(&longUrl)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrURLNotFound
	}

	if err != nil {
		return "", err
	}

	return longUrl, nil
}

func (repo *PostgresRepository) DeleteUrl(
	ctx context.Context,
	userId int64,
	shortCode string,
) error {

	query := `
		DELETE FROM urls
		where user_id = $1 and short_code = $2
	`

	res, err := repo.db.Exec(
		ctx,
		query,
		userId,
		shortCode,
	)

	if err != nil {
		return err
	}

	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrorNoRowsAffected
	}

	return nil
}
