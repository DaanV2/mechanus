package application

import (
	"context"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// Preview returns what every target would be instructed with when the scene was played for the first time with the
// variant (empty for the default). The configuration doesn't have to be saved. Nothing is instructed, and no state is
// read or written: the active scene is not touched. Info boards show the journal of the campaign being played.
func (s *SceneService) Preview(ctx context.Context, cfg *scenes.Config, variantID string) (scenes.Ref, scenes.Instructions, error) {
	ctx, span := startSpan(ctx, "scenes.Preview", attrSceneID.String(cfg.ID), attrVariantID.String(variantID))
	defer span.End()

	var none scenes.Instructions
	if err := cfg.Validate(); err != nil {
		return scenes.Ref{}, none, err
	}
	// The configuration may come from the editor, which has no shared tokens with it
	s.configs.ResolveSharedTokens(ctx, cfg)
	scene, err := scenes.Load(cfg, nil)
	if err != nil {
		return scenes.Ref{}, none, err
	}
	if variantID != "" {
		if err := scene.SetVariant(variantID); err != nil {
			return scenes.Ref{}, none, err
		}
	}
	ins, err := scene.Instructions()
	if err != nil {
		return scenes.Ref{}, none, err
	}

	s.lock.Lock()
	campaignID := s.campaignID
	looks := s.readLooks(ctx, scene)
	s.lock.Unlock()

	board := s.readBoard(ctx, campaignID)
	for target := range ins.Screens {
		screen := ins.Screens[target]
		dressCharacters(screen.Entities, looks)
		if screen.View == scenes.ViewInfoBoard {
			screen.InfoBoard = scenes.NewInfoBoard(board, screen.Handout)
			ins.Screens[target] = screen
		}
	}

	return scene.Ref(), ins, nil
}
