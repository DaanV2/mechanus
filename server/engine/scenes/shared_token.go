package scenes

import (
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/engine/resources"
)

var (
	// ErrTokenExists is returned when a token is created with the ID of another.
	ErrTokenExists = errors.New("there is a token with this id already")
	// ErrTokenNotFound is returned when there is no token of the GM's own with the ID.
	ErrTokenNotFound = errors.New("no such token")
)

// SharedToken is a shared token as it is listed.
type SharedToken struct {
	Ref   string // The ID entities refer to it with, with the pack it is in (see [resources.JoinID])
	Pack  string // Empty for the GM's own
	Token Token
}

// ValidateSharedToken checks a shared token of a pack, or of the GM when pack is empty.
func ValidateSharedToken(token *Token, pack string) error {
	if err := token.Validate(); err != nil {
		return err
	}
	for _, look := range token.Looks {
		if !resources.IsSharedAsset(look.Asset) {
			return fmt.Errorf("%w: look %q: a shared token can only use %s assets", ErrInvalidToken, look.Name, resources.SharedAssetPrefix)
		}
		other, _, namesPack := resources.CutPackShared(look.Asset)
		if namesPack && pack != "" && other != pack {
			return fmt.Errorf("%w: look %q: a pack can't refer to another pack", ErrInvalidToken, look.Name)
		}
	}

	return nil
}

// CheckTokenReferences refuses a scene of a pack that refers to the token of another pack.
func CheckTokenReferences(cfg *Config, pack string) error {
	if pack == "" {
		return nil
	}
	for i := range cfg.Entities {
		if other, _ := resources.SplitID(cfg.Entities[i].Token); other != "" && other != pack {
			return fmt.Errorf("%w: entity %q: a pack can't refer to another pack", ErrInvalidEntity, cfg.Entities[i].ID)
		}
	}

	return nil
}
