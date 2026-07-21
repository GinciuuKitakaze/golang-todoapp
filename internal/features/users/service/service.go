package users_service

import (
	"context"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_hashing "github.com/GinciuuKitakaze/golang-todoapp/internal/core/hashing"
)

type UserService struct {
	usersRepository UsersRepository
	hasher          core_hashing.Hasher
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		id int,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		id int,
	) error

	PatchUser(
		ctx context.Context,
		id int,
		user domain.User,
	) (domain.User, error)
}

func NewUsersService(
	usersRepository UsersRepository,
	hasher core_hashing.Hasher,
) *UserService {
	return &UserService{
		usersRepository: usersRepository,
		hasher:          hasher,
	}
}
