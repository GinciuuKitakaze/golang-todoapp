package core_hashing

import (
	"fmt"
	"regexp"

	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

type Bcrypt struct {
}

type Hasher interface {
	GeneratePasswordHash(password string) (string, error)
	CheckPasswordHash(password string, hash string) error
	ValidatePassword(password string) error
}

func NewBcrypt() *Bcrypt {
	return &Bcrypt{}
}

func (b *Bcrypt) GeneratePasswordHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("generate password hash %w", err)
	}
	return string(hash), nil
}

func (b *Bcrypt) CheckPasswordHash(password string, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return fmt.Errorf("check password hash %w", err)
	}
	return nil
}

func (b *Bcrypt) ValidatePassword(password string) error {
	passwordLen := len([]rune(password))

	if passwordLen < 10 || passwordLen > 65 {
		return fmt.Errorf(
			"invalid password length: %d: %w",
			passwordLen,
			core_errors.ErrInvalidArgument,
		)
	}

	numRegexp := regexp.MustCompile(`[0-9]`)
	if !numRegexp.MatchString(password) {
		return fmt.Errorf(
			"password must contain at least one digit: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	upperRegexp := regexp.MustCompile(`[A-Z]`)
	if !upperRegexp.MatchString(password) {
		return fmt.Errorf(
			"password must contain at least one uppercase letter: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	lowerRegexp := regexp.MustCompile(`[a-z]`)
	if !lowerRegexp.MatchString(password) {
		return fmt.Errorf(
			"password must contain at least one lowercase letter: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	specialRegexp := regexp.MustCompile(`[!@#$%^&*]`)
	if !specialRegexp.MatchString(password) {
		return fmt.Errorf(
			"password must contain at least one special character (!@#$%%^&*): %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
