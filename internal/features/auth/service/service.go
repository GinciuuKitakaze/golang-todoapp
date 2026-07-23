package auth_service

import (
	"context"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_hashing "github.com/GinciuuKitakaze/golang-todoapp/internal/core/hashing"
)

type AuthService struct {
	authRepository AuthRepository
	hasher         core_hashing.Hasher
}

type AuthRepository interface {
	GetUser(
		ctx context.Context,
		fullName string,
	) (domain.User, error)
}
