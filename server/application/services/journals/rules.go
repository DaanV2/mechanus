package journals

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// The longest the texts of a journal may be, in characters.
const (
	MaxTitle = 200
	MaxText  = 20_000
	MaxNote  = 5_000
)

var (
	// ErrInvalidTitle is returned when an entry has no title, or a too long one.
	ErrInvalidTitle = errors.New("the title cannot be empty or longer than 200 characters")
	// ErrInvalidText is returned when the text of an entry is too long.
	ErrInvalidText = errors.New("the text cannot be longer than 20000 characters")
	// ErrInvalidNote is returned when a note has no text, or too much of it.
	ErrInvalidNote = errors.New("a note cannot be empty or longer than 5000 characters")
)

// EntryContent checks the title and text of an entry, and returns the title without surrounding spaces.
func EntryContent(title, text string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > MaxTitle {
		return "", ErrInvalidTitle
	}
	if utf8.RuneCountInString(text) > MaxText {
		return "", ErrInvalidText
	}

	return title, nil
}

// NoteText checks the text of a note, and returns it without surrounding spaces.
func NoteText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxNote {
		return "", ErrInvalidNote
	}

	return text, nil
}
