package models

import "time"

// APIToken is a token of the event API. Revoking one deletes it.
type APIToken struct {
	Model
	// The name the admin gave it, shown with its messages
	Name string
	// What it may do, space separated
	Scopes string
	// The session (JTI) of the token
	JTI string
	// The admin that created it
	CreatedBy string
	ExpiresAt time.Time
}
