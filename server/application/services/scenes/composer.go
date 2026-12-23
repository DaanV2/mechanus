package scenes

import (
	"context"
	"fmt"

	"github.com/DaanV2/mechanus/server/application/observability"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel/trace"
)

// RulerReader reads how a campaign measures distance.
type RulerReader interface {
	Ruler(ctx context.Context, campaignID string) (scenes.Ruler, error)
}

// CharacterLookReader reads the tokens stored on characters.
type CharacterLookReader interface {
	// CharacterLooks returns the looks of the character's token, none for a character without a token or that
	// doesn't exist.
	CharacterLooks(ctx context.Context, characterID string) ([]scenes.Look, error)
}

// Composer builds the complete instructions of a scene: what the scene itself says, filled in with the journal,
// distance settings and character tokens as they are at that moment. It keeps no copy of any of them.
type Composer struct {
	journal    journals.Reader
	rulers     RulerReader
	characters CharacterLookReader
}

// NewComposer creates a new Composer. Each reader can be nil: info boards are then empty, rulers use the defaults
// and the tokens of characters are placeholders.
func NewComposer(journal journals.Reader, rulers RulerReader, characters CharacterLookReader) *Composer {
	return &Composer{journal: journal, rulers: rulers, characters: characters}
}

// Compose returns the instructions of the scene when it is played by the campaign. Only what a screen shows is read.
// What can't be read is left out and logged, as that must not keep the GM from the scene.
func (c *Composer) Compose(ctx context.Context, campaignID string, scene *scenes.Scene) (scenes.Instructions, error) {
	// Not stopped with the request: a browser that went away would look like a journal that can't be read
	ctx, span := startSpan(context.WithoutCancel(ctx), "scenes.Compose",
		observability.AttrCampaignID.String(campaignID), observability.AttrSceneID.String(scene.ID()))
	defer span.End()

	ins, err := scene.Instructions()
	if err != nil {
		xtrace.Fail(span, err)

		return ins, err
	}

	var showsBoard, showsMap bool
	for target := range ins.Screens {
		showsBoard = showsBoard || ins.Screens[target].View == scenes.ViewInfoBoard
		showsMap = showsMap || ins.Screens[target].View == scenes.ViewBattleMap
	}
	var entries []scenes.JournalEntry
	if showsBoard {
		entries = c.entries(ctx, campaignID)
	}
	var ruler scenes.Ruler
	var looks map[string][]scenes.Look
	if showsMap {
		ruler = c.ruler(ctx, campaignID)
		looks = c.looks(ctx, scene)
	}

	for target := range ins.Screens {
		screen := ins.Screens[target]
		if screen.View == scenes.ViewBattleMap {
			dressCharacters(screen.Entities, looks)
			own := ruler
			screen.Ruler = &own
		}
		if screen.View == scenes.ViewInfoBoard {
			screen.InfoBoard = scenes.NewInfoBoard(entries, screen.Handout)
		}
		ins.Screens[target] = screen
	}

	return ins, nil
}

// VisibleEntries returns what info boards may show of the campaign's journal, none without a campaign.
func (c *Composer) VisibleEntries(ctx context.Context, campaignID string) ([]scenes.JournalEntry, error) {
	if c.journal == nil || campaignID == "" {
		return nil, nil
	}

	entries, err := c.journal.VisibleEntries(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("reading the journal of campaign %q: %w", campaignID, err)
	}

	return entries, nil
}

// entries is [Composer.VisibleEntries] where a change can't be refused. When the journal can't be read the boards
// are emptied: what they showed may have been hidden since.
func (c *Composer) entries(ctx context.Context, campaignID string) []scenes.JournalEntry {
	entries, err := c.VisibleEntries(ctx, campaignID)
	if err != nil {
		xtrace.Fail(trace.SpanFromContext(ctx), err)
		SceneLogger.From(ctx, "campaignId", campaignID).Error("info boards are empty, the journal can't be read", "error", err)
	}

	return entries
}

// ruler reads the distance settings of the campaign, the defaults when they can't be read.
func (c *Composer) ruler(ctx context.Context, campaignID string) scenes.Ruler {
	if c.rulers == nil || campaignID == "" {
		return scenes.NewRuler("", 0)
	}
	ruler, err := c.rulers.Ruler(ctx, campaignID)
	if err != nil {
		xtrace.Fail(trace.SpanFromContext(ctx), err)
		SceneLogger.From(ctx, "campaignId", campaignID).Error("rulers use the defaults, the campaign can't be read", "error", err)

		return scenes.NewRuler("", 0)
	}

	return ruler
}

// looks reads the looks of the characters the entities of the scene look like, by character ID. The entities of a
// character that can't be read are placeholders.
func (c *Composer) looks(ctx context.Context, scene *scenes.Scene) map[string][]scenes.Look {
	result := map[string][]scenes.Look{}
	if c.characters == nil {
		return result
	}
	entities := scene.VisibleEntities()
	for i := range entities {
		id := entities[i].CharacterToken
		if _, ok := result[id]; ok || id == "" {
			continue
		}
		looks, err := c.characters.CharacterLooks(ctx, id)
		if err != nil {
			err = fmt.Errorf("reading the token of character %q: %w", id, err)
			xtrace.Fail(trace.SpanFromContext(ctx), err)
			SceneLogger.From(ctx, "sceneId", scene.ID(), "characterId", id).
				Error("entity drawn as a placeholder, its character token can't be read", "error", err)
		}
		result[id] = looks
	}

	return result
}

// dressCharacters fills in the art of the entities that look like a character, from their looks.
func dressCharacters(entities []scenes.Entity, looks map[string][]scenes.Look) {
	for i := range entities {
		if id := entities[i].CharacterToken; id != "" {
			entities[i].Art = scenes.Art(looks[id], "")
		}
	}
}
