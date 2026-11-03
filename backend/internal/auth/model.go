package auth

type User struct {
	ID           int64  `db:"id"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
}

type NewUser struct {
	Email        string
	PasswordHash string
	Name         string
	Phone        string
}
