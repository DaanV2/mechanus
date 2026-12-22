package resources

import "strings"

const (
	// PacksFolder is the folder content packs are in, one folder per pack.
	PacksFolder = "packs"
	// PackSeparator separates the ID of a pack from the ID of a resource in it, as in goblin-caves:cave. It can't
	// occur in a plain ID. A combined ID is never a file name: Windows doesn't allow the separator in one.
	PackSeparator = ":"
)

// SplitID splits an ID into the pack it is from, empty for a resource of the GM's own, and the ID within it.
// Neither part is checked, see [ValidID].
func SplitID(id string) (pack, local string) {
	if pack, local, ok := strings.Cut(id, PackSeparator); ok {
		return pack, local
	}

	return "", id
}

// JoinID combines the ID of a pack and of a resource in it. An empty pack leaves the ID plain.
func JoinID(pack, local string) string {
	if pack == "" {
		return local
	}

	return pack + PackSeparator + local
}

// ValidID reports whether id can be the ID of a pack, or of a resource without its pack: letters, digits, - and _,
// which are safe in file names on every system.
func ValidID(id string) bool {
	if id == "" {
		return false
	}

	return !strings.ContainsFunc(id, func(r rune) bool {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return false
		default:
			return true
		}
	})
}
