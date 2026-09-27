package user

// Profile is the subset of the users row the profile screen reads and writes.
// AvatarPath is relative to UPLOAD_DIR and nil when no avatar is set.
type Profile struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	Email      string  `db:"email"`
	Phone      string  `db:"phone"`
	AvatarPath *string `db:"avatar_path"`
}
