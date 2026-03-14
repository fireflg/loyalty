package postgres

import (
	"context"
	_ "database/sql"
	"errors"
	"github.com/fireflg/loyalty/internal/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

var _ user.Repository = (*UserRepository)(nil)

func (r *UserRepository) GetByLogin(ctx context.Context, login string) (*user.User, error) {

	u := user.User{}

	query := `
	SELECT id, login, password_hash
	FROM users
	WHERE login=$1
	`

	err := r.db.QueryRow(ctx, query, login).
		Scan(&u.ID, &u.Login, &u.PasswordHash)

	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, user.ErrInvalidCredentials
		}

		return nil, err
	}

	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {

	query := `
	INSERT INTO users (login, password_hash)
	VALUES ($1,$2)
	RETURNING id
	`

	err := r.db.QueryRow(ctx, query, u.Login, u.PasswordHash).
		Scan(&u.ID)

	if err != nil {

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return user.ErrLoginTaken
		}

		return err
	}

	return nil
}
