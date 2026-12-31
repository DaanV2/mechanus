package users

import (
	"context"
	"errors"

	"github.com/DaanV2/mechanus/server/engine/authentication"
)

// ErrWrongPassword is returned when the current password given to change a password is wrong.
var ErrWrongPassword = errors.New("current password is wrong")

// SessionRevokeError is returned when a password was replaced, but the sessions of the user could not be revoked.
type SessionRevokeError struct {
	Err error
}

// Error implements error.
func (e *SessionRevokeError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the failure of the revocation.
func (e *SessionRevokeError) Unwrap() error {
	return e.Err
}

// CheckPassword returns [ErrWrongPassword] when current isn't the password of the user. A user that can't be
// looked up returns the error of the database.
func (s *Service) CheckPassword(ctx context.Context, id, current string) error {
	user, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	ok, err := authentication.ComparePassword(user.PasswordHash, []byte(current))
	if err != nil || !ok {
		return ErrWrongPassword
	}

	return nil
}

// ChangePassword replaces the password of the user and signs them out of every session but keepSession. It returns
// how many sessions were revoked, and a [*SessionRevokeError] when only that failed.
func (s *Service) ChangePassword(ctx context.Context, id, keepSession, password string) (int64, error) {
	return s.replacePassword(ctx, id, password, keepSession)
}

// ResetPassword replaces the password of the user and signs them out of every session, whoever knew the old
// password shouldn't stay logged in. Errors are those of [Service.ChangePassword].
func (s *Service) ResetPassword(ctx context.Context, id, password string) (int64, error) {
	return s.replacePassword(ctx, id, password)
}

func (s *Service) replacePassword(ctx context.Context, id, password string, keep ...string) (int64, error) {
	if err := s.UpdatePassword(ctx, id, []byte(password)); err != nil {
		return 0, err
	}
	revoked, err := s.sessions.RevokeUser(ctx, id, keep...)
	if err != nil {
		return 0, &SessionRevokeError{Err: err}
	}

	return revoked, nil
}
