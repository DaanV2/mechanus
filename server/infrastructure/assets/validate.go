package assets

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxPathLength = 512
	maxNameLength = 255
	// reservedRunes can't be used in a file name on every system, or separate paths on some.
	reservedRunes = `\:*?"<>|`
)

// validatePath checks the path of an asset to be managed, relative to a scene's folder or the shared folder.
// The rules are the same on every system, so a config folder can be moved from one to another, and are stricter
// than what keeps a path inside its folder: on Windows `\` separates folders too, `:` names a stream of a file and
// trailing dots and spaces are dropped from names.
func validatePath(p string) error {
	if err := validateNames(p); err != nil {
		return err
	}
	if _, ok := mediaTypes[strings.ToLower(path.Ext(p))]; !ok {
		return fmt.Errorf("path %q: %w", p, ErrUnsupportedType)
	}

	return nil
}

// validateNames checks that a path stays inside its folder and that each part of it can be used as a name.
func validateNames(p string) error {
	if p == "." || len(p) > maxPathLength || !utf8.ValidString(p) || !fs.ValidPath(p) {
		return fmt.Errorf("path %q: %w", p, ErrInvalidAsset)
	}
	for name := range strings.SplitSeq(p, "/") {
		if !validName(name) {
			return fmt.Errorf("path %q: %w: %q can't be used as a name", p, ErrInvalidAsset, name)
		}
	}

	return nil
}

// isAssetPath reports whether p passes [validatePath].
func isAssetPath(p string) bool {
	return validatePath(p) == nil
}

// validName reports whether name can be used for one folder or file. Hidden names (starting with a dot) are refused.
func validName(name string) bool {
	if name == "" || len(name) > maxNameLength {
		return false
	}
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, " ") || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	if strings.ContainsFunc(name, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune(reservedRunes, r) }) {
		return false
	}

	return !isDeviceName(name)
}

// isDeviceName reports whether Windows treats name as a device, with or without an extension.
func isDeviceName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))

	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	number, ok := strings.CutPrefix(base, "COM")
	if !ok {
		number, ok = strings.CutPrefix(base, "LPT")
	}

	return ok && utf8.RuneCountInString(number) == 1 && strings.ContainsAny(number, "0123456789¹²³")
}
