package core_errors

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrConflict        = errors.New("conflict")
	ErrUserIDNotFound  = errors.New("userID not found in context")
	ErrForbidden       = errors.New("forbidden")
)
