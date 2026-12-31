package users

import "time"

// SetClock replaces the clock of the attempt limiter.
func (a *Authenticator) SetClock(now func() time.Time) {
	a.limiter.now = now
}

// SetCompare replaces the password comparison.
func (a *Authenticator) SetCompare(compare func(hash, password []byte) (bool, error)) {
	a.compare = compare
}

// LoginFailureWindow exposes loginFailureWindow to the tests.
const LoginFailureWindow = loginFailureWindow

// LoginMaxFailures exposes loginMaxFailures to the tests.
const LoginMaxFailures = loginMaxFailures
