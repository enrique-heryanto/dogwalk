package user

import "time"

// Profile is the subset of the users row the profile screen reads and writes.
// AvatarPath is relative to UPLOAD_DIR and nil when no avatar is set.
type Profile struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	Email      string  `db:"email"`
	Phone      string  `db:"phone"`
	AvatarPath *string `db:"avatar_path"`
}

// WalkerAttributes are the walker-editable matchmaking fields of a walker
// profile. The list values (dog sizes, energy levels, ...) are validated by
// the request's oneof tags; the DB stores plain TEXT[].
type WalkerAttributes struct {
	ServiceRadiusKm       int      `db:"service_radius_km"`
	AcceptedSizes         []string `db:"accepted_sizes"`
	AcceptedEnergyLevels  []string `db:"accepted_energy_levels"`
	HandledLeashBehaviors []string `db:"handled_leash_behaviors"`
	HandledTemperaments   []string `db:"handled_temperaments"`
	AcceptedAgeGroups     []string `db:"accepted_age_groups"`
	HandlesReactiveDogs   bool     `db:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool     `db:"handles_escape_artists"`
}

// WalkerProfile is a walker_profiles row, one-to-one with users. It has no
// location of its own: the service area is ServiceRadiusKm around the user's
// latitude/longitude. Its list fields can't be scanned into directly; the
// repository reads rows through walkerProfileRow.
type WalkerProfile struct {
	UserID int64 `db:"user_id"`
	WalkerAttributes
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type NewWalkerProfile struct {
	UserID int64
	WalkerAttributes
}
