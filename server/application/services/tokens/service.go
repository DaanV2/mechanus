// Package tokens lets the shared tokens be read and changed.
package tokens

import (
	"context"
	"slices"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// Store reads and writes the shared tokens.
type Store interface {
	// ListTokens returns the shared tokens that can be used, sorted by reference.
	ListTokens(ctx context.Context) ([]scenes.SharedToken, error)
	// SaveToken writes one of the GM's own shared tokens: a new one with create, else an existing one.
	SaveToken(ctx context.Context, token *scenes.Token, create bool) error
	// DeleteToken removes one of the GM's own shared tokens.
	DeleteToken(ctx context.Context, id string) error
}

// Service manages the shared tokens.
type Service struct {
	store  Store
	images scenes.ImageLibrary
}

// NewService creates a new Service, images checks the art of tokens.
func NewService(store Store, images scenes.ImageLibrary) *Service {
	return &Service{store: store, images: images}
}

// List returns the shared tokens that can be used.
func (s *Service) List(ctx context.Context) ([]scenes.SharedToken, error) {
	return s.store.ListTokens(ctx)
}

// Save writes one of the GM's own shared tokens: a new one with create, else an existing one. Unusable art returns
// [scenes.ErrInvalidTokenImage] or [scenes.ErrInvalidToken].
func (s *Service) Save(ctx context.Context, token *scenes.Token, create bool) error {
	// Art the token has already may have been removed from the assets since
	list, err := s.store.ListTokens(ctx)
	if err != nil {
		return err
	}
	var current []scenes.Look
	if i := slices.IndexFunc(list, func(t scenes.SharedToken) bool { return t.Ref == token.ID }); i >= 0 && !create {
		current = list[i].Token.Looks
	}
	if err := scenes.CheckLookArt(s.images, token.Looks, current, ""); err != nil {
		return err
	}

	return s.store.SaveToken(ctx, token, create)
}

// Delete removes one of the GM's own shared tokens.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.store.DeleteToken(ctx, id)
}
