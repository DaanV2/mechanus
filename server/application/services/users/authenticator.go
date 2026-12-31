package users

import (
	"context"
	"errors"
	"sync"

	"github.com/DaanV2/mechanus/server/engine/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

var (
	// ErrInvalidCredentials is returned for an unknown username and for a wrong password alike.
	ErrInvalidCredentials = errors.New("username/password is invalid")
	// ErrTooManyLoginAttempts is returned when a username is locked out after too many failed logins.
	ErrTooManyLoginAttempts = errors.New("too many failed login attempts, try again later")
)

// LookupError is a login that was refused because the user could not be looked up. It is an
// [ErrInvalidCredentials] too: the caller is told the same, the failure is only for the logs.
type LookupError struct {
	Err error
}

// Error implements error.
func (e *LookupError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the failure of the lookup, and [ErrInvalidCredentials].
func (e *LookupError) Unwrap() []error {
	return []error{e.Err, ErrInvalidCredentials}
}

// UserFinder looks up a user by name, see [Service.FindByUsername].
type UserFinder interface {
	FindByUsername(ctx context.Context, username string) (*models.User, error)
}

// Authenticator checks passwords, and locks a username out after too many failures.
type Authenticator struct {
	users   UserFinder
	limiter *loginLimiter
	compare func(hash, password []byte) (bool, error)
}

// NewAuthenticator creates a new Authenticator.
func NewAuthenticator(users UserFinder) *Authenticator {
	return &Authenticator{users: users, limiter: newLoginLimiter(), compare: authentication.ComparePassword}
}

// dummyPasswordHash is compared against when the username doesn't exist,
// so an unknown username takes as long as a wrong password and doesn't reveal which usernames exist.
var dummyPasswordHash = sync.OnceValue(func() []byte {
	hash, _ := authentication.HashPassword([]byte("mechanus-dummy-password"))

	return hash
})

// Authenticate returns the user the password belongs to. It returns [ErrInvalidCredentials], a [*LookupError] or,
// without checking the password, [ErrTooManyLoginAttempts].
func (a *Authenticator) Authenticate(ctx context.Context, username, password string) (*models.User, error) {
	if !a.limiter.Allowed(username) {
		return nil, ErrTooManyLoginAttempts
	}

	user, err := a.users.FindByUsername(ctx, username)
	hash := dummyPasswordHash()
	if err == nil {
		hash = user.PasswordHash
	}

	ok, cerr := a.compare(hash, []byte(password))
	if err != nil || cerr != nil || !ok {
		a.limiter.Failed(username)
		if err != nil && !persistence.IsNotExist(err) {
			return nil, &LookupError{Err: err}
		}

		return nil, ErrInvalidCredentials
	}
	a.limiter.Succeeded(username)

	return user, nil
}
