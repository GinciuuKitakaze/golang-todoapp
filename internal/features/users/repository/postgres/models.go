package users_postgres_repository

import "github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"

type UserModel struct {
	ID            int
	Version       int
	FullName      string
	PhoneNumber   *string
	Password_hash string
	Email         string
}

func userDomainsFromModels(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))

	for i, user := range users {
		userDomains[i] = domain.NewUser(
			user.ID,
			user.Version,
			user.FullName,
			user.PhoneNumber,
			user.Password_hash,
			user.Email,
		)
	}

	return userDomains
}
