package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

var ErrProfileNotFound = errors.New("profile not found")

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) GetByID(ctx context.Context, id int64) (Profile, error) {
	const query = `SELECT id, name, email, phone, avatar_path FROM users WHERE id = $1`

	var p Profile
	if err := r.db.GetContext(ctx, &p, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, ErrProfileNotFound
		}
		return Profile{}, err
	}

	return p, nil
}

func (r *sqlxRepository) Update(ctx context.Context, params UpdateParams) (Profile, error) {
	// email and avatar_path aren't inputs here, so they're the only columns
	// worth reading back; name and phone come from params.
	const query = `
		UPDATE users
		SET name = $2, phone = $3, updated_at = now()
		WHERE id = $1
		RETURNING email, avatar_path
	`

	var row struct {
		Email      string  `db:"email"`
		AvatarPath *string `db:"avatar_path"`
	}
	if err := r.db.GetContext(ctx, &row, query, params.UserID, params.Name, params.Phone); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, ErrProfileNotFound
		}
		return Profile{}, err
	}

	return Profile{
		ID:         params.UserID,
		Name:       params.Name,
		Email:      row.Email,
		Phone:      params.Phone,
		AvatarPath: row.AvatarPath,
	}, nil
}

func (r *sqlxRepository) SetAvatarPath(ctx context.Context, userID int64, path *string) (Profile, *string, error) {
	// Joining users to itself gives access to the pre-UPDATE row: `old` is the
	// snapshot as it was before this statement, so old.avatar_path is the path
	// being replaced. That saves a transaction just to read the value first.
	const query = `
		UPDATE users AS u
		SET avatar_path = $2, updated_at = now()
		FROM users AS old
		WHERE u.id = old.id AND u.id = $1
		RETURNING old.avatar_path AS previous_avatar_path, u.name, u.email, u.phone
	`

	var row struct {
		Previous *string `db:"previous_avatar_path"`
		Name     string  `db:"name"`
		Email    string  `db:"email"`
		Phone    string  `db:"phone"`
	}
	if err := r.db.GetContext(ctx, &row, query, userID, path); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, nil, ErrProfileNotFound
		}
		return Profile{}, nil, err
	}

	return Profile{
		ID:         userID,
		Name:       row.Name,
		Email:      row.Email,
		Phone:      row.Phone,
		AvatarPath: path,
	}, row.Previous, nil
}
