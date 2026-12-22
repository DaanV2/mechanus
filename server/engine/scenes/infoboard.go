package scenes

// JournalEntry is what an info board may show of an entry of the campaign's journal.
type JournalEntry struct {
	ID    string
	Title string
	Text  string
	Image string // Reference to a shared image asset, empty for none
}

// InfoBoard is the content of an info board view. It is derived from the journal, never stored.
type InfoBoard struct {
	Entries []InfoBoardEntry
	Handout *JournalEntry // Nil when none is shown
}

// InfoBoardEntry is an entry as it is listed on an info board.
type InfoBoardEntry struct {
	ID    string
	Title string
}

// NewInfoBoard makes the board from the entries that may be shown, with the handout when it is one of them.
func NewInfoBoard(visible []JournalEntry, handout string) *InfoBoard {
	board := &InfoBoard{}
	for i := range visible {
		board.Entries = append(board.Entries, InfoBoardEntry{ID: visible[i].ID, Title: visible[i].Title})
		if visible[i].ID == handout {
			entry := visible[i]
			board.Handout = &entry
		}
	}

	return board
}
