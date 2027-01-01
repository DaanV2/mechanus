package models

import "github.com/DaanV2/mechanus/server/engine/scenes"

// Character is a player's character in a campaign. Scene entities can be linked to one, which gives
// its owner control of the entity's token.
type Character struct {
	Model
	Name       string
	CampaignID string `gorm:"index"`
	// The player the character belongs to
	OwnerID string `gorm:"index"`
	// Looks are the looks of the character's token, none while the character has no token
	Looks []scenes.Look `gorm:"serializer:json"`
	// Values are the bars and conditions of the character, which follow it from scene to scene
	Values scenes.EntityValues `gorm:"serializer:json"`
}
