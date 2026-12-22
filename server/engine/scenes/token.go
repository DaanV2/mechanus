package scenes

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

// SharedAssetPrefix starts an asset reference into a shared folder. After a pack ID and [PackSeparator] it points
// into the shared folder of that pack.
const SharedAssetPrefix = "shared:/"

// MaxLookSize is the largest width and height of a look, in grid units.
const MaxLookSize = 20

// ErrInvalidToken is returned for a token definition that can't be used.
var ErrInvalidToken = errors.New("invalid token")

// Token is the definition of how something looks on a battle map: a name and one or more looks. Tokens are shared
// between scenes (files of their own), part of a scene (see [Config.Tokens]) or stored on a character.
type Token struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Looks []Look `json:"looks"` // The first one is drawn unless another is chosen
}

// Look is one appearance of a [Token].
type Look struct {
	Name  string            `json:"name"`           // Unique within the token
	Asset string            `json:"asset"`          // Image of the token
	Size  *vectors.Vector2D `json:"size,omitempty"` // Size in grid units, nil for one cell
}

// TokenArt is what an entity is drawn with. It is derived from its token and never stored.
type TokenArt struct {
	Asset string
	Size  *vectors.Vector2D
	// Location is what Asset is relative to: the ID of the scene that defines the token, the pack of a shared
	// token with an empty scene (see [JoinID]), or empty for the GM's own shared folder.
	Location string
}

// Art returns the art of the first look, nil without looks.
func Art(looks []Look, location string) *TokenArt {
	if len(looks) == 0 {
		return nil
	}

	return &TokenArt{Asset: looks[0].Asset, Size: looks[0].Size, Location: location}
}

// ValidTokenID reports whether id can be the ID of a token, without its pack: one or more IDs (see [ValidID])
// separated by /, the folders of a shared token and its file name.
func ValidTokenID(id string) bool {
	for part := range strings.SplitSeq(id, "/") {
		if !ValidID(part) {
			return false
		}
	}

	return true
}

// Validate checks the token has an ID, a name and usable looks.
func (t *Token) Validate() error {
	if !ValidTokenID(t.ID) {
		return fmt.Errorf("%w: id %q: use letters, digits, - and _, and / between folders", ErrInvalidToken, t.ID)
	}
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("%w: %q: no name", ErrInvalidToken, t.ID)
	}
	if len(t.Looks) == 0 {
		return fmt.Errorf("%w: %q: no looks", ErrInvalidToken, t.ID)
	}
	if err := ValidateLooks(t.Looks); err != nil {
		return fmt.Errorf("%q: %w", t.ID, err)
	}

	return nil
}

// ValidateLooks checks every look has its own name, art and a positive size.
func ValidateLooks(looks []Look) error {
	names := map[string]bool{}
	for i := range looks {
		l := &looks[i]
		if strings.TrimSpace(l.Name) == "" {
			return fmt.Errorf("%w: look %d: no name", ErrInvalidToken, i)
		}
		if names[l.Name] {
			return fmt.Errorf("%w: look %q: defined more than once", ErrInvalidToken, l.Name)
		}
		names[l.Name] = true
		if l.Asset == "" {
			return fmt.Errorf("%w: look %q: no asset", ErrInvalidToken, l.Name)
		}
		if err := validateLookSize(l.Size); err != nil {
			return fmt.Errorf("%w: look %q: %w", ErrInvalidToken, l.Name, err)
		}
	}

	return nil
}

// validateLookSize is [validateSize] with a limit: players set the size of their characters' tokens.
func validateLookSize(size *vectors.Vector2D) error {
	if size != nil && !(size.X <= MaxLookSize && size.Y <= MaxLookSize) { // Not a >, so NaN is refused too
		return fmt.Errorf("size must be at most %d, got %v x %v", MaxLookSize, size.X, size.Y)
	}

	return validateSize(size)
}

// CharacterImageFolder is the folder of the images of a character's token, below the GM's shared folder.
func CharacterImageFolder(ownerID, characterID string) string {
	return path.Join("characters", ownerID, characterID)
}

// IsSharedAsset reports whether ref points into a shared folder, the only art a token outside a scene can use.
// A pack ID limits it to the shared folder of that pack.
func IsSharedAsset(ref string) bool {
	if pack, rest, ok := strings.Cut(ref, PackSeparator+SharedAssetPrefix); ok {
		return ValidID(pack) && below(rest)
	}

	rest, ok := strings.CutPrefix(ref, SharedAssetPrefix)

	return ok && below(rest)
}

// below reports whether a path stays inside the folder it starts in.
func below(p string) bool {
	return p != "." && fs.ValidPath(p)
}

// ValidateTokens checks the scene's own tokens and the way its entities refer to tokens.
func (c *Config) ValidateTokens() error {
	ids := map[string]bool{}
	for i := range c.Tokens {
		t := &c.Tokens[i]
		if err := t.Validate(); err != nil {
			return err
		}
		if !ValidID(t.ID) {
			return fmt.Errorf("%w: %q: a token of a scene has no folders", ErrInvalidToken, t.ID)
		}
		if ids[t.ID] {
			return fmt.Errorf("%w: %q: defined more than once", ErrInvalidToken, t.ID)
		}
		ids[t.ID] = true
	}
	for i := range c.Entities {
		if e := &c.Entities[i]; e.Token != "" && e.CharacterToken != "" {
			return fmt.Errorf("%w: entity %q: set token or character_token, not both", ErrInvalidEntity, e.ID)
		}
	}

	return nil
}

// SceneToken returns the token the scene defines itself with the given ID.
func (c *Config) SceneToken(id string) (*Token, bool) {
	for i := range c.Tokens {
		if c.Tokens[i].ID == id {
			return &c.Tokens[i], true
		}
	}

	return nil, false
}

// TokenArt returns what an entity referring to ref is drawn with: the scene's own token, or else the shared one.
// Nil when there is no such token.
func (c *Config) TokenArt(ref string) *TokenArt {
	if t, ok := c.SceneToken(ref); ok {
		return Art(t.Looks, c.ID)
	}
	t, ok := c.SharedTokens[ref]
	if !ok {
		return nil
	}
	pack, _ := SplitID(ref)
	if pack == "" {
		pack, _ = SplitID(c.ID)
	}
	location := ""
	if pack != "" {
		location = JoinID(pack, "")
	}

	return Art(t.Looks, location)
}
