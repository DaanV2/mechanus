package scenes_test

import (
	"context"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type recordingListener struct {
	transitions []*scenes.Transition
}

func (l *recordingListener) SceneChanged(_ context.Context, t *scenes.Transition) {
	l.transitions = append(l.transitions, t)
}

var _ = Describe("SceneEvents.AfterSceneChange", func() {
	var (
		svc      *appscenes.SceneService
		listener *recordingListener
	)

	BeforeEach(func(ctx SpecContext) {
		configs := configStore{
			"tavern": {ID: "tavern", Variants: []scenes.Variant{{ID: "night"}}},
			"road":   {ID: "road"},
		}
		room := devices.NewRoom("room", "Living room")
		bus := appevents.NewEventBus()
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     &stateStore{saved: map[string]scenes.State{}},
			Sessions:   sessions(&stateStore{}),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil),
		})
		play(ctx, svc, campaign)
		listener = &recordingListener{}
		bus.Scenes.AfterSceneChange.Register(listener.SceneChanged)
	})

	It("is called for scene and variant switches", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.SetVariant(ctx, "night")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Activate(ctx, "road", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(listener.transitions).To(HaveLen(3))
		Expect(listener.transitions[0].From.IsZero()).To(BeTrue())
		Expect(listener.transitions[1].To).To(Equal(scenes.Ref{SceneID: "tavern", VariantID: "night"}))
		Expect(listener.transitions[2].From).To(Equal(scenes.Ref{SceneID: "tavern", VariantID: "night"}))
		Expect(listener.transitions[2].To).To(Equal(scenes.Ref{SceneID: "road"}))
	})

	It("is not called for changes within a variant", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Adjust(ctx, scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {On: false}}})
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Activate(ctx, "tavern", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(listener.transitions).To(HaveLen(1))
	})
})
