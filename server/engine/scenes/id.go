package scenes

import (
	"regexp"
	"strings"
)

var (
	validID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	// Hyphens are part of a run too, so "a - b" doesn't turn into "a---b".
	notInWords = regexp.MustCompile(`[^A-Za-z0-9_]+`)
)

// IDFromName turns a name, such as that of a file, into a scene ID. IDs consist of ASCII letters, digits, - and _.
// A name that is an ID already is kept; otherwise every run of other characters becomes one hyphen, without
// hyphens at the ends. The result is empty when nothing of the name can be used.
func IDFromName(name string) string {
	if validID.MatchString(name) {
		return name
	}

	return strings.Trim(notInWords.ReplaceAllString(name, "-"), "-")
}
