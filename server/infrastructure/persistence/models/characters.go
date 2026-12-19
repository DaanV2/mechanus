package models

// Character is a player's character in a campaign. Scene entities can be linked to one, which gives
// its owner control of the entity's token.
type Character struct {
	Model
	Name       string
	CampaignID string `gorm:"index"`
	// The player the character belongs to
	OwnerID string `gorm:"index"`
}
