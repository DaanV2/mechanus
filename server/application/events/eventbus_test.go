package events_test

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("EventBus", func() {
	It("tells who listens to an event, and nobody once it is cleaned up", func(ctx SpecContext) {
		bus := appevents.NewEventBus()
		var calls []string
		record := func(name string) func(context.Context, string) {
			return func(context.Context, string) { calls = append(calls, name) }
		}
		bus.Campaigns.AfterUpdate.Register(record("campaign updated"))
		bus.Campaigns.AfterDelete.Register(record("campaign deleted"))
		bus.Campaigns.AfterMembersChange.Register(record("members"))
		bus.Characters.AfterTokenChange.Register(record("token"))
		bus.Journals.AfterChange.Register(record("entries"))
		bus.Journals.AfterNotesChange.Register(record("notes"))
		bus.Scenes.AfterLiveChange.Register(func(context.Context, appevents.LiveChange) { calls = append(calls, "live") })
		bus.Scenes.AfterSceneChange.Register(func(context.Context, *scenes.Transition) { calls = append(calls, "scene") })
		bus.Sessions.AfterSwitch.Register(func(context.Context, appevents.IDSwitch) { calls = append(calls, "switch") })
		bus.Campaigns.AfterEdit.Register(func(context.Context, appevents.Edit) { calls = append(calls, "campaign edit") })
		bus.Characters.AfterEdit.Register(func(context.Context, appevents.Edit) { calls = append(calls, "character edit") })
		bus.Journals.AfterEdit.Register(func(context.Context, appevents.Edit) { calls = append(calls, "entry edit") })
		callAll := func() {
			bus.Campaigns.AfterEdit.Call(ctx, appevents.Edit{})
			bus.Characters.AfterEdit.Call(ctx, appevents.Edit{})
			bus.Journals.AfterEdit.Call(ctx, appevents.Edit{})
			bus.Campaigns.AfterUpdate.Call(ctx, "")
			bus.Campaigns.AfterDelete.Call(ctx, "")
			bus.Campaigns.AfterMembersChange.Call(ctx, "")
			bus.Characters.AfterTokenChange.Call(ctx, "")
			bus.Journals.AfterChange.Call(ctx, "")
			bus.Journals.AfterNotesChange.Call(ctx, "")
			bus.Scenes.AfterLiveChange.Call(ctx, appevents.LiveChange{})
			bus.Scenes.AfterSceneChange.Call(ctx, nil)
			bus.Sessions.AfterSwitch.Call(ctx, appevents.IDSwitch{})
		}

		callAll()
		Expect(calls).To(Equal([]string{"campaign edit", "character edit", "entry edit", "campaign updated", "campaign deleted", "members", "token", "entries", "notes", "live", "scene", "switch"}))

		calls = nil
		Expect(bus.ShutdownCleanup(ctx)).To(Succeed())
		callAll()
		Expect(calls).To(BeEmpty())
	})
})
