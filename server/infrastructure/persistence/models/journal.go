package models

// JournalEntry is an entry of a campaign's journal: a quest, clue or handout.
type JournalEntry struct {
	Model
	CampaignID string `gorm:"index"`
	Title      string
	Text       string
	// Reference to a shared image asset, empty for none
	Image string
	// Hidden entries are only shown to GMs
	Hidden bool
}

// JournalNote is what a user wrote down under a journal entry.
type JournalNote struct {
	Model
	EntryID  string `gorm:"index"`
	AuthorID string `gorm:"index"`
	Text     string
	// Shared notes are seen by everyone who sees the entry, others only by their author and GMs
	Shared bool
}
