package users_service

import (
	"context"
	"fmt"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

func (s *UserService) PatchUser(
	ctx context.Context,
	id int,
	patch domain.UserPatch,
	password *string,
) (domain.User, error) {
	// 1. get user by id
	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}
	// 2. apply patch to user
	if err := user.ApplyPatch(patch); err != nil {
		return domain.User{}, fmt.Errorf("apply user patch: %w", err)
	}
	// 3. handle password: validate and hash if provided
	if password != nil {
		if err := s.hasher.ValidatePassword(*password); err != nil {
			return domain.User{}, fmt.Errorf("validate password: %w", err)
		}

		passwordHash, err := s.hasher.GeneratePasswordHash(*password)
		if err != nil {
			return domain.User{}, fmt.Errorf("generate password hash: %w", err)
		}

		user.Password_hash = passwordHash
	}
	// 4. save pacthed user in repository
	patchedUser, err := s.usersRepository.PatchUser(ctx, id, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("patch user: %w", err)
	}

	return patchedUser, nil
}
