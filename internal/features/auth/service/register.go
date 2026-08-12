package auth_service

import (
	"context"
	"fmt"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

func (s *AuthService) Register(
	ctx context.Context,
	user domain.User,
	password string,
) (domain.User, error) {
	// 1. Валидация пользователя
	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}
	// 2. Валидация пароля
	if err := s.hasher.ValidatePassword(password); err != nil {
		return domain.User{}, fmt.Errorf("validate password: %w", err)
	}

	// 2. Преобразовать пароль в хэш
	passwordHash, err := s.hasher.GeneratePasswordHash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("generate password hash: %w", err)
	}

	user.Password_hash = passwordHash

	// 3. Создание пользователя
	user, err = s.authRepository.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
