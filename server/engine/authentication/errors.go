package authentication

import (
	"errors"
)

var (
	// ErrEmptyPassword is returned when attempting to set an empty password.
	ErrEmptyPassword = errors.New("password cannot be empty")
)
