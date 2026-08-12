package domain

import (
	"fmt"
	"regexp"

	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
)

type User struct {
	ID      int
	Version int

	FullName      string
	PhoneNumber   *string
	Password_hash string
	Email         string
}

func NewUser(
	id int,
	version int,
	fullName string,
	phoneNumber *string,
	password_hash string,
	email string,
) User {
	return User{
		ID:            id,
		Version:       version,
		FullName:      fullName,
		PhoneNumber:   phoneNumber,
		Password_hash: password_hash,
		Email:         email,
	}
}

func NewUserUnitialized(
	fullName string,
	phoneNumber *string,
	password_hash string,
	email string,
) User {
	return NewUser(
		UninitializedID,
		UninitializedVersion,
		fullName,
		phoneNumber,
		password_hash,
		email,
	)
}

func (u *User) Validate() error {
	fullNameLen := len([]rune(u.FullName))
	if fullNameLen < 3 || fullNameLen > 100 {
		return fmt.Errorf(
			"invalid `FullName` len: %d: %w",
			fullNameLen,
			core_errors.ErrInvalidArgument,
		)
	}

	if u.PhoneNumber != nil {
		phoneNumberLen := len([]rune(*u.PhoneNumber))
		if phoneNumberLen < 10 || phoneNumberLen > 15 {
			return fmt.Errorf(
				"invalid `PhoneNumber` len: %d: %w",
				phoneNumberLen,
				core_errors.ErrInvalidArgument,
			)
		}

		re := regexp.MustCompile(`^\+[0-9]+$`)

		if !re.MatchString(*u.PhoneNumber) {
			return fmt.Errorf(
				"invalid `PhoneNumber` format: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if u.Email == "" {
		return fmt.Errorf("email is required: %w", core_errors.ErrInvalidArgument)
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(u.Email) {
		return fmt.Errorf("invalid email format: %w", core_errors.ErrInvalidArgument)
	}

	if len(u.Email) > 255 {
		return fmt.Errorf("email too long (max 255): %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

type UserPatch struct {
	FullName    Nyllable[string]
	PhoneNumber Nyllable[string]
	Email       Nyllable[string]
}

func NewUserPatch(
	fullName Nyllable[string],
	phoneNumber Nyllable[string],
	email Nyllable[string],
) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
		Email:       email,
	}
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf(
			"`FullName` can`t be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Email.Set && p.Email.Value == nil {
		return fmt.Errorf(
			"`Email` can`t be patched to NULL: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if patch.FullName.Set {
		tmp.FullName = *patch.FullName.Value
	}

	if patch.PhoneNumber.Set {
		tmp.PhoneNumber = patch.PhoneNumber.Value
	}

	if patch.Email.Set {
		tmp.Email = *patch.Email.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp

	return nil
}
