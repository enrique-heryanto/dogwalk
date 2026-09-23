package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var ErrUserNotFound = errors.New("user not found")
var ErrEmailTaken = errors.New("email already registered")

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	const query = `SELECT id, email, password_hash, role FROM users WHERE email = $1`

	var u User
	err := r.db.GetContext(ctx, &u, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}

	return u, nil
}

func (r *sqlxRepository) Create(ctx context.Context, u NewUser) (User, error) {
	const query = `
		INSERT INTO users (role, email, password_hash, name, phone)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id int64
	err := r.db.GetContext(ctx, &id, query, u.Role, u.Email, u.PasswordHash, u.Name, u.Phone)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}

	return User{
		ID:           id,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         u.Role,
	}, nil
}
