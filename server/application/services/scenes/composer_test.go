package scenes_test

import (
	"context"
	"errors"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/codes"
)

// campaignData is what scenes show of a campaign. It counts the reads, fails them with err, and like a database
// refuses a context that has ended.
type campaignData struct {
	entries []scenes.JournalEntry
	ruler   scenes.Ruler
	looks   []scenes.Look
	err     error

	journalReads, rulerReads, lookReads int
}

func (c *campaignData) VisibleEntries(ctx context.Context, _ string) ([]scenes.JournalEntry, error) {
	c.journalReads++

	return c.entries, errors.Join(c.err, ctx.Err())
}

func (c *campaignData) Ruler(ctx context.Context, _ string) (scenes.Ruler, error) {
	c.rulerReads++

	return c.ruler, errors.Join(c.err, ctx.Err())
}

func (c *campaignData) CharacterLooks(ctx context.Context, _ string) ([]scenes.Look, error) {
	c.lookReads++
	if err := errors.Join(c.err, ctx.Err()); err != nil {
		return nil, err
	}

	return c.looks, nil
}

var _ = Describe("Composer", func() {
	var data *campaignData

	load := func(views map[string]scenes.ViewKind) *scenes.Scene {
		GinkgoHelper()
		screens := map[string]scenes.ScreenInstruction{}
		for target, view := range views {
			screens[target] = scenes.ScreenInstruction{View: view, Handout: "map"}
		}
		scene, err := scenes.Load(&scenes.Config{
			ID:           "cave",
			Entities:     []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer, CharacterToken: "robin"}},
			Instructions: scenes.Instructions{Screens: screens},
		}, nil)
		Expect(err).ToNot(HaveOccurred())

		return scene
	}
	everything := map[string]scenes.ViewKind{"table": scenes.ViewBattleMap, "wall": scenes.ViewInfoBoard}

	BeforeEach(func() {
		exporter.Reset()
		data = &campaignData{
			entries: []scenes.JournalEntry{{ID: "map", Title: "Map"}},
			ruler:   scenes.NewRuler("", 10),
			looks:   []scenes.Look{{Name: "normal", Asset: "robin.png"}},
		}
	})

	It("fills in the journal, the ruler and the tokens of characters", func(ctx SpecContext) {
		ins, err := appscenes.NewComposer(data, data, data, nil, nil).Compose(ctx, campaign, load(everything))
		Expect(err).ToNot(HaveOccurred())

		Expect(ins.Screens["wall"].InfoBoard.Handout.Title).To(Equal("Map"))
		Expect(ins.Screens["table"].Ruler).To(Equal(&data.ruler))
		Expect(ins.Screens["table"].Entities[0].Art.Asset).To(Equal("robin.png"))
		Expect(spanNamed("scenes.Compose").Status.Code).ToNot(Equal(codes.Error))
	})

	It("reads only what a screen shows", func(ctx SpecContext) {
		composer := appscenes.NewComposer(data, data, data, nil, nil)

		_, err := composer.Compose(ctx, campaign, load(map[string]scenes.ViewKind{"wall": scenes.ViewScenery}))
		Expect(err).ToNot(HaveOccurred())
		Expect([]int{data.journalReads, data.rulerReads, data.lookReads}).To(Equal([]int{0, 0, 0}))

		_, err = composer.Compose(ctx, campaign, load(map[string]scenes.ViewKind{"wall": scenes.ViewInfoBoard}))
		Expect(err).ToNot(HaveOccurred())
		Expect([]int{data.journalReads, data.rulerReads, data.lookReads}).To(Equal([]int{1, 0, 0}))

		_, err = composer.Compose(ctx, campaign, load(map[string]scenes.ViewKind{"table": scenes.ViewBattleMap}))
		Expect(err).ToNot(HaveOccurred())
		Expect([]int{data.journalReads, data.rulerReads, data.lookReads}).To(Equal([]int{1, 1, 1}))
	})

	It("leaves out what can't be read, logging each once", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(specCtx)
		data.err = errors.New("database is gone")

		ins, err := appscenes.NewComposer(data, data, data, nil, nil).Compose(ctx, campaign, load(everything))
		Expect(err).ToNot(HaveOccurred())

		Expect(ins.Screens["wall"].InfoBoard).To(Equal(&scenes.InfoBoard{}))
		Expect(*ins.Screens["table"].Ruler).To(Equal(scenes.NewRuler("", 0)))
		Expect(ins.Screens["table"].Entities[0].Art).To(BeNil())
		Expect(logs.Lines()).To(HaveLen(3))
		Expect(logs.Lines()).To(HaveEach(HaveKeyWithValue("level", "error")))
		Expect(spanNamed("scenes.Compose").Status.Code).To(Equal(codes.Error))
	})

	It("works without readers", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(specCtx)

		ins, err := appscenes.NewComposer(nil, nil, nil, nil, nil).Compose(ctx, campaign, load(everything))
		Expect(err).ToNot(HaveOccurred())

		Expect(ins.Screens["wall"].InfoBoard).To(Equal(&scenes.InfoBoard{}))
		Expect(*ins.Screens["table"].Ruler).To(Equal(scenes.NewRuler("", 0)))
		Expect(logs.Lines()).To(BeEmpty())
	})

	It("isn't stopped by a request that ended", func(specCtx SpecContext) {
		ctx, cancel := context.WithCancel(specCtx)
		cancel()

		ins, err := appscenes.NewComposer(data, data, data, nil, nil).Compose(ctx, campaign, load(everything))
		Expect(err).ToNot(HaveOccurred())

		Expect(ins.Screens["wall"].InfoBoard.Entries).To(HaveLen(1))
		Expect(ins.Screens["table"].Entities[0].Art).ToNot(BeNil())
	})
})

var _ = Describe("Refresh", func() {
	var (
		data   *campaignData
		screen *flakyDriver
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		for target, id := range map[string]string{"table": "tv", "wall": "wall-tv"} {
			room.AddDevice(&devices.Device{ID: id, Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
			Expect(room.Bind(target, id)).To(Succeed())
		}
		configs := configStore{"cave": {ID: "cave", Instructions: scenes.Instructions{Screens: map[string]scenes.ScreenInstruction{
			"table": {View: scenes.ViewBattleMap, Asset: "cave-map"},
			"wall":  {View: scenes.ViewInfoBoard},
		}}}}
		data = &campaignData{}
		screen = &flakyDriver{integration: devices.IntegrationScreen, blocked: map[string]chan struct{}{}}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(data, data, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, screen),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		screen.applied = nil
		exporter.Reset()
	})

	It("instructs only the devices that show something else now", func(ctx SpecContext) {
		data.entries = []scenes.JournalEntry{{ID: "map", Title: "Map"}}
		svc.Refresh(ctx, campaign)
		Expect(screen.applied).To(HaveLen(1))
		Expect(screen.applied[0].device).To(Equal("wall-tv"))

		svc.Refresh(ctx, campaign)
		Expect(screen.applied).To(HaveLen(1), "nothing changed since")
	})

	It("ignores a campaign that isn't being played", func(ctx SpecContext) {
		data.entries = []scenes.JournalEntry{{ID: "map", Title: "Map"}}
		svc.Refresh(ctx, "another")
		Expect(screen.applied).To(BeEmpty())
	})

	It("logs a device that can't be reached, and fails its span", func(specCtx SpecContext) {
		ctx, logs := util_test.CaptureLogs(specCtx)
		data.entries = []scenes.JournalEntry{{ID: "map", Title: "Map"}}
		screen.setErr(errors.New("screen is gone"))

		svc.Refresh(ctx, campaign)
		Expect(logs.Lines()).To(ConsistOf(And(HaveKeyWithValue("level", "warn"), HaveKeyWithValue("campaignId", campaign))))
		Expect(spanNamed("scenes.Refresh").Status.Code).To(Equal(codes.Error))
	})

	It("empties the info boards when the campaign is deleted, leaving the rest", func(ctx SpecContext) {
		data.entries = []scenes.JournalEntry{{ID: "map", Title: "Map"}}
		svc.Refresh(ctx, campaign)
		screen.applied = nil

		svc.CampaignDeleted(ctx, campaign)
		Expect(screen.applied).To(HaveLen(1))
		ins, _ := screen.applied[0].instruction.(scenes.ScreenInstruction)
		Expect(ins.InfoBoard.Entries).To(BeEmpty())
		Expect(svc.Active().IsZero()).To(BeTrue())
	})
})
