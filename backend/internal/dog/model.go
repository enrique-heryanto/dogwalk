package dog

import "time"

// Attributes are the owner-editable fields of a dog, shared by create and
// update so both write the exact same set of columns.
type Attributes struct {
	Name               string  `db:"name"`
	Age                int     `db:"age"`
	Breed              string  `db:"breed"`
	SizeKg             float64 `db:"size_kg"`
	AvgWalkTimeMinutes int     `db:"avg_walk_time_minutes"`
	FeedingPermissions string  `db:"feeding_permissions"`
	SpecialNeeds       string  `db:"special_needs"`
	VaccinationInfo    string  `db:"vaccination_info"`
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
