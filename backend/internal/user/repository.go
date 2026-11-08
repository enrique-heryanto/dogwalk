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
	// the walker's service area on, or when clearing it would leave their
	// walker profile without one.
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
		},
		AcceptingBookings: r.AcceptingBookings,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

type sqlxRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *sqlxRepository {
	return &sqlxRepository{db: db}
}

func (r *sqlxRepository) GetByID(ctx context.Context, id int64) (Profile, error) {
	const query = `
		SELECT id, name, email, phone, avatar_path, address, latitude, longitude
		FROM users
		WHERE id = $1
	`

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
	if params.Address != nil {
		return r.update(ctx, r.db, params)
	}

	// Clearing the location must not leave a walker profile without one.
	// The check can't share a statement with the lock: a statement that waits
	// on CreateWalkerProfile's FOR SHARE still reads with the snapshot it
	// started with, so it would miss the profile that insert just committed.
	// Locking first and checking in a later statement (READ COMMITTED takes a
	// new snapshot) sees it. A CreateWalkerProfile arriving after the lock
	// waits for this commit and then finds no location.
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return Profile{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	if err := tx.GetContext(ctx, &id, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, params.UserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, ErrProfileNotFound
		}
		return Profile{}, err
	}

	var hasWalkerProfile bool
	if err := tx.GetContext(ctx, &hasWalkerProfile,
		`SELECT EXISTS (SELECT 1 FROM walker_profiles WHERE user_id = $1)`, params.UserID,
	); err != nil {
		return Profile{}, err
	}
	if hasWalkerProfile {
		return Profile{}, ErrLocationRequired
	}

	p, err := r.update(ctx, tx, params)
	if err != nil {
		return Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return Profile{}, err
	}

	return p, nil
}

// update writes the editable columns through q, the pool or Update's
// transaction. email and avatar_path aren't inputs here, so they're the only
// columns worth reading back; the rest come from params.
func (r *sqlxRepository) update(ctx context.Context, q sqlx.QueryerContext, params UpdateParams) (Profile, error) {
	const query = `
		UPDATE users
		SET name = $2, phone = $3, address = $4, latitude = $5, longitude = $6, updated_at = now()
		WHERE id = $1
		RETURNING email, avatar_path
	`

	var row struct {
		Email      string  `db:"email"`
		AvatarPath *string `db:"avatar_path"`
	}
	err := sqlx.GetContext(ctx, q, &row, query,
		params.UserID, params.Name, params.Phone,
		params.Address, params.Latitude, params.Longitude,
	)
	if err != nil {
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
		Address:    params.Address,
		Latitude:   params.Latitude,
		Longitude:  params.Longitude,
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
		RETURNING old.avatar_path AS previous_avatar_path, u.name, u.email, u.phone,
		          u.address, u.latitude, u.longitude
	`

	var row struct {
		Previous  *string  `db:"previous_avatar_path"`
		Name      string   `db:"name"`
		Email     string   `db:"email"`
		Phone     string   `db:"phone"`
		Address   *string  `db:"address"`
		Latitude  *float64 `db:"latitude"`
		Longitude *float64 `db:"longitude"`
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
		Address:    row.Address,
		Latitude:   row.Latitude,
		Longitude:  row.Longitude,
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
		UserID:            w.UserID,
		WalkerAttributes:  w.WalkerAttributes,
		AcceptingBookings: w.AcceptingBookings,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}, nil
}

func (r *sqlxRepository) UpdateWalkerProfile(ctx context.Context, params UpdateWalkerProfileParams) (WalkerProfile, error) {
	// No location check: a profile only exists for a user with a location, and
	// that location can't be cleared while the profile exists.
	// accepting_bookings isn't set here (SetAcceptingBookings owns it), so it's
	// returned: the caller doesn't know it.
	const query = `
		UPDATE walker_profiles
		SET service_radius_km = $2,
		    accepted_sizes = $3, accepted_energy_levels = $4, handled_leash_behaviors = $5,
		    handled_temperaments = $6, accepted_age_groups = $7,
		    handles_reactive_dogs = $8, handles_escape_artists = $9,
		    updated_at = now()
		WHERE user_id = $1
		RETURNING accepting_bookings, created_at, updated_at
	`

	var row struct {
		AcceptingBookings bool      `db:"accepting_bookings"`
		CreatedAt         time.Time `db:"created_at"`
		UpdatedAt         time.Time `db:"updated_at"`
	}
	a := params.WalkerAttributes
	err := r.db.GetContext(ctx, &row, query,
		params.UserID, a.ServiceRadiusKm,
		a.AcceptedSizes, a.AcceptedEnergyLevels, a.HandledLeashBehaviors,
		a.HandledTemperaments, a.AcceptedAgeGroups,
		a.HandlesReactiveDogs, a.HandlesEscapeArtists,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return WalkerProfile{}, ErrWalkerProfileNotFound
		}
		return WalkerProfile{}, err
	}

	return WalkerProfile{
		UserID:            params.UserID,
		WalkerAttributes:  a,
		AcceptingBookings: row.AcceptingBookings,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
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

// publicProfileRow is a users row with its walker_profiles row LEFT JOINed
// on: the walker columns are all NULL when there's no bookable profile.
type publicProfileRow struct {
	ID                    int64     `db:"id"`
	Name                  string    `db:"name"`
	AvatarPath            *string   `db:"avatar_path"`
	ServiceRadiusKm       *int      `db:"service_radius_km"`
	AcceptedSizes         textArray `db:"accepted_sizes"`
	AcceptedEnergyLevels  textArray `db:"accepted_energy_levels"`
	HandledLeashBehaviors textArray `db:"handled_leash_behaviors"`
	HandledTemperaments   textArray `db:"handled_temperaments"`
	AcceptedAgeGroups     textArray `db:"accepted_age_groups"`
	HandlesReactiveDogs   *bool     `db:"handles_reactive_dogs"`
	HandlesEscapeArtists  *bool     `db:"handles_escape_artists"`
}

// GetPublicProfile reads a user's public fields plus their walker profile,
// joined only while it's accepting bookings (the same "bookable" rule as
// booking create), so a paused or missing profile both read as no walker.
func (r *sqlxRepository) GetPublicProfile(ctx context.Context, id int64) (PublicProfile, error) {
	const query = `
		SELECT u.id, u.name, u.avatar_path,
		       w.service_radius_km,
		       w.accepted_sizes, w.accepted_energy_levels, w.handled_leash_behaviors,
		       w.handled_temperaments, w.accepted_age_groups,
		       w.handles_reactive_dogs, w.handles_escape_artists
		FROM users AS u
		LEFT JOIN walker_profiles AS w ON w.user_id = u.id AND w.accepting_bookings
		WHERE u.id = $1
	`

	var row publicProfileRow
	if err := r.db.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PublicProfile{}, ErrProfileNotFound
		}
		return PublicProfile{}, err
	}

	p := PublicProfile{ID: row.ID, Name: row.Name, AvatarPath: row.AvatarPath}
	if row.ServiceRadiusKm != nil {
		// The walker columns are NOT NULL, so one being set means all are.
		p.Walker = &WalkerAttributes{
			ServiceRadiusKm:       *row.ServiceRadiusKm,
			AcceptedSizes:         row.AcceptedSizes,
			AcceptedEnergyLevels:  row.AcceptedEnergyLevels,
			HandledLeashBehaviors: row.HandledLeashBehaviors,
			HandledTemperaments:   row.HandledTemperaments,
			AcceptedAgeGroups:     row.AcceptedAgeGroups,
			HandlesReactiveDogs:   *row.HandlesReactiveDogs,
			HandlesEscapeArtists:  *row.HandlesEscapeArtists,
		}
	}

	return p, nil
}
