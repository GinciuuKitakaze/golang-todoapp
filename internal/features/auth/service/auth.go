package auth_service

import (
	"context"
)

func (s *AuthService) Login(
	ctx context.Context,
	login LoginInput,
) (LoginResult, error) {

	//user, err := s.authRepository.GetUser(ctx, login.FullName)
	return LoginResult{}, nil

}
