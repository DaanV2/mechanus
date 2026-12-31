package scenes

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/resources"
)

// ErrInvalidTokenImage is returned when the art of a look is not a shared image asset.
var ErrInvalidTokenImage = errors.New("the image has to be an existing image, for a player one of the character's own")

// ImageLibrary tells which asset references are images that exist.
type ImageLibrary interface {
	// HasImage reports whether the reference of a shared asset is an image that exists.
	HasImage(ref string) bool
	// IsImageName reports whether a file of this name is an image.
	IsImageName(name string) bool
}

// CheckLookArt accepts usable looks of which the art is a shared image whose reference starts with within. Art the
// token already has, in current, stays usable, also when it was removed from the assets since or was chosen by a GM,
// so it doesn't block editing the other looks.
func CheckLookArt(images ImageLibrary, looks, current []Look, within string) error {
	if err := ValidateLooks(looks); err != nil {
		return err
	}
	for _, look := range looks {
		if slices.ContainsFunc(current, func(c Look) bool { return c.Asset == look.Asset }) {
			continue
		}
		if !resources.IsSharedAsset(look.Asset) || !strings.HasPrefix(look.Asset, within) || !images.HasImage(look.Asset) {
			return fmt.Errorf("look %q: %w", look.Name, ErrInvalidTokenImage)
		}
	}

	return nil
}
