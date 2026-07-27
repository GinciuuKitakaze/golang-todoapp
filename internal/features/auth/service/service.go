package auth_service

import (
	"context"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_hashing "github.com/GinciuuKitakaze/golang-todoapp/internal/core/hashing"
	core_jwt "github.com/GinciuuKitakaze/golang-todoapp/internal/core/jwt"
)

type AuthService struct {
	authRepository AuthRepository
	hasher         core_hashing.Hasher
	tokenManager   core_jwt.TokenManager
}

func NewAuthService(
	authRepository AuthRepository,
	hasher core_hashing.Hasher,
	tokenManager core_jwt.TokenManager,
) *AuthService {
	return &AuthService{
		authRepository: authRepository,
		hasher:         hasher,
		tokenManager:   tokenManager,
	}
}

type AuthRepository interface {
	GetUser(
		ctx context.Context,
		email string,
	) (domain.User, error)

	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
}
