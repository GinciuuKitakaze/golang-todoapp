package auth_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_postgres_pool "github.com/GinciuuKitakaze/golang-todoapp/internal/core/repository/postgres/pool"
)

func (r *AuthRepository) GetUser(
	ctx context.Context,
	email string,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, version, full_name, phone_number, password_hash, email
	FROM todoapp.users
	WHERE email=$1;
	`
	row := r.pool.QueryRow(ctx, query, email)

	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
		&userModel.Password_hash,
		&userModel.Email,
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf(
				"user with full name='%s' : %w",
				email,
				core_errors.ErrNotFound,
			)
		}

		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.PhoneNumber,
		userModel.Password_hash,
		userModel.Email,
	)

	return userDomain, nil

}
