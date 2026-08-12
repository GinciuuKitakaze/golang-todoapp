package auth_postgres_repository

import (
	"context"
	"fmt"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

func (r *AuthRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	// 1. Делаем запрос в бд
	query := `INSERT INTO todoapp.users (full_name, phone_number, password_hash, email)
    VALUES ($1, $2, $3, $4)
	RETURNING id, version, full_name, phone_number, password_hash, email;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		user.FullName,
		user.PhoneNumber,
		user.Password_hash,
		user.Email,
	)

	// 2. Считываем данные в модель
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
		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	// 3. Преобразуем данные модели в структру domain.user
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
