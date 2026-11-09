package dog

import "time"

// Attributes are the owner-editable fields of a dog, shared by create and
// update so both write the exact same set of columns. The enum-like string
// fields (Sex, Size, EnergyLevel, LeashBehavior, Temperament) are validated
// by the request's oneof tags; the DB stores plain TEXT.
type Attributes struct {
	Name               string    `db:"name"`
	Breed              string    `db:"breed"`
	Sex                string    `db:"sex"`
	BirthDate          time.Time `db:"birth_date"`
	Size               string    `db:"size"`
	EnergyLevel        string    `db:"energy_level"`
	LeashBehavior      string    `db:"leash_behavior"`
	Temperament        string    `db:"temperament"`
	IsReactive         bool      `db:"is_reactive"`
	IsEscapeArtist     bool      `db:"is_escape_artist"`
	AvgWalkTimeMinutes int       `db:"avg_walk_time_minutes"`
	FeedingPermissions string    `db:"feeding_permissions"`
	SpecialNeeds       string    `db:"special_needs"`
	VaccinationInfo    string    `db:"vaccination_info"`
	OtherNotes         string    `db:"other_notes"`
}

// Dog is an active (not soft-deleted) dogs row. AvatarPath is relative to
// UPLOAD_DIR and nil when no avatar is set.
type Dog struct {
	ID      int64 `db:"id"`
	OwnerID int64 `db:"owner_id"`
	Attributes
	AvatarPath *string   `db:"avatar_path"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type NewDog struct {
	OwnerID int64
	Attributes
}
