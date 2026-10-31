package user

import "time"

// Profile is the subset of the users row the profile screen reads and writes.
// AvatarPath is relative to UPLOAD_DIR and nil when no avatar is set. The
// location (Address, Latitude, Longitude) is all set or all nil.
type Profile struct {
	ID         int64    `db:"id"`
	Name       string   `db:"name"`
	Email      string   `db:"email"`
	Phone      string   `db:"phone"`
	AvatarPath *string  `db:"avatar_path"`
	Address    *string  `db:"address"`
	Latitude   *float64 `db:"latitude"`
	Longitude  *float64 `db:"longitude"`
}

// WalkerAttributes are the walker-editable fields of a walker profile: the
// matchmaking fields plus AcceptingBookings, the walker's own switch for
// whether they can be booked at all. The list values (dog sizes, energy
// levels, ...) are validated by the request's oneof tags; the DB stores plain
// TEXT[].
type WalkerAttributes struct {
	ServiceRadiusKm       int      `db:"service_radius_km"`
	AcceptedSizes         []string `db:"accepted_sizes"`
	AcceptedEnergyLevels  []string `db:"accepted_energy_levels"`
	HandledLeashBehaviors []string `db:"handled_leash_behaviors"`
	HandledTemperaments   []string `db:"handled_temperaments"`
	AcceptedAgeGroups     []string `db:"accepted_age_groups"`
	HandlesReactiveDogs   bool     `db:"handles_reactive_dogs"`
	HandlesEscapeArtists  bool     `db:"handles_escape_artists"`
	AcceptingBookings     bool     `db:"accepting_bookings"`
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

// AcceptingBookings is the walker's on/off switch on its own, for the route
// that sets only that - the client already has the rest of the profile.
type AcceptingBookings struct {
	AcceptingBookings bool
	UpdatedAt         time.Time
}

type NewWalkerProfile struct {
	UserID int64
	WalkerAttributes
}
