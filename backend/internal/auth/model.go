package auth

type User struct {
	ID           int64  `db:"id"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
	Role         string `db:"role"`
}

type NewUser struct {
	Role         string
	Email        string
	PasswordHash string
	Name         string
	Phone        string
}
