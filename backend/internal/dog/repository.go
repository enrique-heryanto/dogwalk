package dog

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

// ErrDogNotFound is returned when no active dog matches both the id and the
// owner — a soft-deleted dog or another owner's dog is indistinguishable from
// a missing one.
var ErrDogNotFound = errors.New("dog not found")

const dogColumns = `
	id, owner_id, name, breed, sex, birth_date,
	size, energy_level, leash_behavior, temperament, is_reactive, is_escape_artist,
	avg_walk_time_minutes,
	feeding_permissions, special_needs, vaccination_info, other_notes,
	avatar_path, created_at, updated_at
`

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) Create(ctx context.Context, d NewDog) (Dog, error) {
	const query = `
		INSERT INTO dogs (
			owner_id, name, breed, sex, birth_date,
			size, energy_level, leash_behavior, temperament, is_reactive, is_escape_artist,
			avg_walk_time_minutes,
			feeding_permissions, special_needs, vaccination_info, other_notes
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at, updated_at
	`

	var row struct {
		ID        int64     `db:"id"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	err := r.db.GetContext(ctx, &row, query,
		d.OwnerID, d.Name, d.Breed, d.Sex, d.BirthDate,
		d.Size, d.EnergyLevel, d.LeashBehavior, d.Temperament, d.IsReactive, d.IsEscapeArtist,
		d.AvgWalkTimeMinutes,
		d.FeedingPermissions, d.SpecialNeeds, d.VaccinationInfo, d.OtherNotes,
	)
	if err != nil {
		return Dog{}, err
	}

	return Dog{
		ID:         row.ID,
		OwnerID:    d.OwnerID,
		Attributes: d.Attributes,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

func (r *sqlxRepository) ListByOwner(ctx context.Context, ownerID int64) ([]Dog, error) {
	const query = `SELECT ` + dogColumns + ` FROM dogs WHERE owner_id = $1 AND deleted_at IS NULL ORDER BY id`

	var dogs []Dog
	if err := r.db.SelectContext(ctx, &dogs, query, ownerID); err != nil {
		return nil, err
	}

	return dogs, nil
}

func (r *sqlxRepository) GetByID(ctx context.Context, ownerID, id int64) (Dog, error) {
	const query = `SELECT ` + dogColumns + ` FROM dogs WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`

	var d Dog
	if err := r.db.GetContext(ctx, &d, query, id, ownerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Dog{}, ErrDogNotFound
		}
		return Dog{}, err
	}

	return d, nil
}

func (r *sqlxRepository) Update(ctx context.Context, params UpdateParams) (Dog, error) {
	// Every editable column is an input here, so only the columns this
	// statement doesn't set are worth reading back.
	const query = `
		UPDATE dogs
		SET name = $3, breed = $4, sex = $5, birth_date = $6,
		    size = $7, energy_level = $8, leash_behavior = $9, temperament = $10,
		    is_reactive = $11, is_escape_artist = $12,
		    avg_walk_time_minutes = $13,
		    feeding_permissions = $14, special_needs = $15, vaccination_info = $16, other_notes = $17,
		    updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
		RETURNING avatar_path, created_at, updated_at
	`

	var row struct {
		AvatarPath *string   `db:"avatar_path"`
		CreatedAt  time.Time `db:"created_at"`
		UpdatedAt  time.Time `db:"updated_at"`
	}
	a := params.Attributes
	err := r.db.GetContext(ctx, &row, query,
		params.DogID, params.OwnerID,
		a.Name, a.Breed, a.Sex, a.BirthDate,
		a.Size, a.EnergyLevel, a.LeashBehavior, a.Temperament, a.IsReactive, a.IsEscapeArtist,
		a.AvgWalkTimeMinutes,
		a.FeedingPermissions, a.SpecialNeeds, a.VaccinationInfo, a.OtherNotes,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Dog{}, ErrDogNotFound
		}
		return Dog{}, err
	}

	return Dog{
		ID:         params.DogID,
		OwnerID:    params.OwnerID,
		Attributes: a,
		AvatarPath: row.AvatarPath,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

func (r *sqlxRepository) SoftDelete(ctx context.Context, ownerID, id int64) error {
	const query = `
		UPDATE dogs
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, id, ownerID)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrDogNotFound
	}

	return nil
}

func (r *sqlxRepository) SetAvatarPath(ctx context.Context, ownerID, id int64, path *string) (Dog, *string, error) {
	// Joining dogs to itself gives access to the pre-UPDATE row: `old` is the
	// snapshot as it was before this statement, so old.avatar_path is the path
	// being replaced. That saves a transaction just to read the value first.
	const query = `
		UPDATE dogs AS d
		SET avatar_path = $3, updated_at = now()
		FROM dogs AS old
		WHERE d.id = old.id AND d.id = $1 AND d.owner_id = $2 AND d.deleted_at IS NULL
		RETURNING old.avatar_path AS previous_avatar_path,
		          d.name, d.breed, d.sex, d.birth_date,
		          d.size, d.energy_level, d.leash_behavior, d.temperament,
		          d.is_reactive, d.is_escape_artist, d.avg_walk_time_minutes,
		          d.feeding_permissions, d.special_needs, d.vaccination_info, d.other_notes,
		          d.created_at, d.updated_at
	`

	var row struct {
		Previous *string `db:"previous_avatar_path"`
		Attributes
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	if err := r.db.GetContext(ctx, &row, query, id, ownerID, path); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Dog{}, nil, ErrDogNotFound
		}
		return Dog{}, nil, err
	}

	return Dog{
		ID:         id,
		OwnerID:    ownerID,
		Attributes: row.Attributes,
		AvatarPath: path,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, row.Previous, nil
}
