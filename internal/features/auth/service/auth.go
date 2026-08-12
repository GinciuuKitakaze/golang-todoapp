package auth_service

import (
	"context"
	"fmt"
)

func (s *AuthService) Login(
	ctx context.Context,
	login LoginInput,
) (LoginResult, error) {
	// 1. Поиск пользователя
	user, err := s.authRepository.GetUser(ctx, login.Email)
	if err != nil {
		return LoginResult{}, fmt.Errorf("failed to get user by full name: %w", err)
	}

	// 2. Проверка пароля
	if err := s.hasher.CheckPasswordHash(login.Password, user.Password_hash); err != nil {
		return LoginResult{}, fmt.Errorf("invalid credentials: %w", err)
	}

	// 3. Генерация токена
	tokenString, err := s.tokenManager.GenerateToken(user.ID)
	if err != nil {
		return LoginResult{}, fmt.Errorf("failed to generate token: %w", err)
	}

	return NewLoginResult(tokenString), nil
}
