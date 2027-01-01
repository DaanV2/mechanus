package models

import "github.com/DaanV2/mechanus/server/engine/scenes"

// Campaign represents a game campaign in the database.
type Campaign struct {
	Model
	Name        string
	Description string
	// How rulers count distance and the size of a grid square; empty and 0 are the defaults
	DiagonalRule  string
	FeetPerSquare float64
	// The user who created the campaign and may manage it, empty for campaigns made before owners were tracked
	OwnerID string  `gorm:"index"`
	Users   []*User `gorm:"many2many:user_campaigns"`
	// The resource bars and condition tags of the campaign
	Definitions scenes.Definitions `gorm:"serializer:json"`
}
