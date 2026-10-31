package user

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jmoiron/sqlx"
)

var ErrProfileNotFound = errors.New("profile not found")

var (
	// ErrWalkerProfileExists is returned when the user already has a walker
	// profile (walker_profiles.user_id is the primary key).
	ErrWalkerProfileExists = errors.New("walker profile already exists")
	// ErrLocationRequired is returned when the user has no location to center
	// the walker's service area on.
	ErrLocationRequired = errors.New("location required")
	// ErrWalkerProfileNotFound is returned when the user has no walker profile.
	ErrWalkerProfileNotFound = errors.New("walker profile not found")
)

// textArray scans a TEXT[] column into a []string. Before Go 1.27,
// database/sql can't: pgx's stdlib driver hands it the array's text form,
// which only a pgtype.Map knows how to decode. A Map caches plans in plain
// maps, so the shared one is guarded by a mutex.
type textArray []string

var (
	arrayTypesMu sync.Mutex
	arrayTypes   = pgtype.NewMap()
)

func (a *textArray) Scan(src any) error {
	arrayTypesMu.Lock()
	defer arrayTypesMu.Unlock()
	return arrayTypes.SQLScanner((*[]string)(a)).Scan(src)
}

// walkerProfileRow is what a walker_profiles row scans into: WalkerProfile's
// []string fields can't be scan targets themselves (see textArray).
type walkerProfileRow struct {
	UserID                int64     `db:"user_id"`
	ServiceRadiusKm       int       `db:"service_radius_km"`
	AcceptedSizes         textArray `db:"accepted_sizes"`
	AcceptedEnergyLevels  textArray `db:"accepted_energy_levels"`
	HandledLeashBehaviors textArray `db:"handled_leash_behaviors"`
	HandledTemperaments   textArray `db:"handled_temperaments"`
	AcceptedAgeGroups     textArray `db:"accepted_age_groups"`
	HandlesReactiveDogs   bool      `db:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool      `db:"handles_escape_artists"`
	AcceptingBookings     bool      `db:"accepting_bookings"`
	CreatedAt             time.Time `db:"created_at"`
	UpdatedAt             time.Time `db:"updated_at"`
}

func (r walkerProfileRow) walkerProfile() WalkerProfile {
	return WalkerProfile{
		UserID: r.UserID,
		WalkerAttributes: WalkerAttributes{
			ServiceRadiusKm:       r.ServiceRadiusKm,
			AcceptedSizes:         r.AcceptedSizes,
			AcceptedEnergyLevels:  r.AcceptedEnergyLevels,
			HandledLeashBehaviors: r.HandledLeashBehaviors,
			HandledTemperaments:   r.HandledTemperaments,
			AcceptedAgeGroups:     r.AcceptedAgeGroups,
			HandlesReactiveDogs:   r.HandlesReactiveDogs,
			HandlesEscapeArtists:  r.HandlesEscapeArtists,
			AcceptingBookings:     r.AcceptingBookings,
		},
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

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

func (r *sqlxRepository) CreateWalkerProfile(ctx context.Context, w NewWalkerProfile) (WalkerProfile, error) {
	// Selecting from users makes the location check part of the insert, so a
	// user without a location inserts nothing. FOR SHARE holds the users row
	// until commit: clearing the location (PUT /me) must lock that row too, so
	// it either waits for this insert and then sees the profile, or commits
	// first and this re-checks the WHERE against the cleared row.
	//
	// A users row that doesn't exist also inserts nothing; with no account
	// deletion that only happens for a token outliving its user, and reporting
	// it as location_required is harmless.
	const query = `
		INSERT INTO walker_profiles (
			user_id, service_radius_km,
			accepted_sizes, accepted_energy_levels, handled_leash_behaviors,
			handled_temperaments, accepted_age_groups,
			handles_reactive_dogs, handles_escape_artists, accepting_bookings
		)
		SELECT id, $2, $3, $4, $5, $6, $7, $8, $9, $10
		FROM users
		WHERE id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL
		FOR SHARE
		RETURNING created_at, updated_at
	`

	var row struct {
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	err := r.db.GetContext(ctx, &row, query,
		w.UserID, w.ServiceRadiusKm,
		w.AcceptedSizes, w.AcceptedEnergyLevels, w.HandledLeashBehaviors,
		w.HandledTemperaments, w.AcceptedAgeGroups,
		w.HandlesReactiveDogs, w.HandlesEscapeArtists, w.AcceptingBookings,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WalkerProfile{}, ErrLocationRequired
		}
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return WalkerProfile{}, ErrWalkerProfileExists
		}
		return WalkerProfile{}, err
	}

	return WalkerProfile{
		UserID:           w.UserID,
		WalkerAttributes: w.WalkerAttributes,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

func (r *sqlxRepository) UpdateWalkerProfile(ctx context.Context, params UpdateWalkerProfileParams) (WalkerProfile, error) {
	// No location check: a profile only exists for a user with a location, and
	// that location can't be cleared while the profile exists.
	const query = `
		UPDATE walker_profiles
		SET service_radius_km = $2,
		    accepted_sizes = $3, accepted_energy_levels = $4, handled_leash_behaviors = $5,
		    handled_temperaments = $6, accepted_age_groups = $7,
		    handles_reactive_dogs = $8, handles_escape_artists = $9,
		    accepting_bookings = $10,
		    updated_at = now()
		WHERE user_id = $1
		RETURNING created_at, updated_at
	`

	var row struct {
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	a := params.WalkerAttributes
	err := r.db.GetContext(ctx, &row, query,
		params.UserID, a.ServiceRadiusKm,
		a.AcceptedSizes, a.AcceptedEnergyLevels, a.HandledLeashBehaviors,
		a.HandledTemperaments, a.AcceptedAgeGroups,
		a.HandlesReactiveDogs, a.HandlesEscapeArtists, a.AcceptingBookings,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WalkerProfile{}, ErrWalkerProfileNotFound
		}
		return WalkerProfile{}, err
	}

	return WalkerProfile{
		UserID:           params.UserID,
		WalkerAttributes: a,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}, nil
}

func (r *sqlxRepository) SetAcceptingBookings(ctx context.Context, params SetAcceptingBookingsParams) (AcceptingBookings, error) {
	const query = `
		UPDATE walker_profiles
		SET accepting_bookings = $2, updated_at = now()
		WHERE user_id = $1
		RETURNING updated_at
	`

	var updatedAt time.Time
	if err := r.db.GetContext(ctx, &updatedAt, query, params.UserID, params.AcceptingBookings); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AcceptingBookings{}, ErrWalkerProfileNotFound
		}
		return AcceptingBookings{}, err
	}

	return AcceptingBookings{
		AcceptingBookings: params.AcceptingBookings,
		UpdatedAt:         updatedAt,
	}, nil
}

func (r *sqlxRepository) GetWalkerProfile(ctx context.Context, userID int64) (WalkerProfile, error) {
	const query = `
		SELECT user_id, service_radius_km,
		       accepted_sizes, accepted_energy_levels, handled_leash_behaviors,
		       handled_temperaments, accepted_age_groups,
		       handles_reactive_dogs, handles_escape_artists, accepting_bookings,
		       created_at, updated_at
		FROM walker_profiles
		WHERE user_id = $1
	`

	var row walkerProfileRow
	if err := r.db.GetContext(ctx, &row, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WalkerProfile{}, ErrWalkerProfileNotFound
		}
		return WalkerProfile{}, err
	}

	return row.walkerProfile(), nil
}
