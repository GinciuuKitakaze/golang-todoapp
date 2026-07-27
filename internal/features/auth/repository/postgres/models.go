package auth_postgres_repository

type UserModel struct {
	ID            int
	Version       int
	FullName      string
	PhoneNumber   *string
	Password_hash string
	Email         string
}
