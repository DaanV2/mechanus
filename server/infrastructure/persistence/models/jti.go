package models

import "time"

// JTI represents a JWT ID in the database for token management.
type JTI struct {
	Model
	UserID  string `gorm:"index"`
	Revoked bool   `gorm:"default:false"`
	// Set for a token with a fixed lifetime, that is never refreshed: it is kept until then
	ExpiresAt *time.Time
}

// Valid checks if the JTI is valid (has an ID and is not revoked).
func (j *JTI) Valid() bool {
	return j.ID != "" && !j.Revoked
}
