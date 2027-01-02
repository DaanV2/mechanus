package scenes_test

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type configStore map[string]*scenes.Config

func (c configStore) GetSceneConfig(_ context.Context, id string) (*scenes.Config, error) {
	if s, ok := c[id]; ok {
		return s, nil
	}

	return nil, scenes.ErrSceneNotFound
}

func (c configStore) ListSceneConfigs(context.Context) ([]*scenes.Config, error) {
	return slices.SortedFunc(maps.Values(c), func(a, b *scenes.Config) int { return cmp.Compare(a.ID, b.ID) }), nil
}

func (configStore) ResolveSharedTokens(context.Context, *scenes.Config) {}

// campaign is the campaign the specs play.
const campaign = "campaign"

// sessions returns a session handler that nobody listens to.
func sessions(store appscenes.SessionStore) *appscenes.SessionHandler {
	return appscenes.NewSessionHandler(store, &appevents.SessionEvents{})
}

// play selects the campaign, scenes can only be activated in one.
func play(ctx context.Context, svc *appscenes.SceneService, campaignID string) {
	GinkgoHelper()
	_, err := svc.SwitchCampaign(ctx, campaignID)
	Expect(err).ToNot(HaveOccurred())
}

// allErrors joins why a change was not made and the errors of devices, for specs that expect none or look for one.
func allErrors(change appscenes.Change, err error) error {
	return errors.Join(err, change.DeviceError())
}

type stateStore struct {
	saved map[string]scenes.State // stored by value, as a database would
	saves int
	err   error // returned by every save of a scene when set

	sceneErrs  map[string]error // returned when saving the scene with that ID
	sessionErr error            // returned when saving a session
	currentErr error            // returned when saving the current campaign

	current  string
	sessions map[string]scenes.Session
}

func (s *stateStore) CurrentCampaign(context.Context) (string, error) { return s.current, nil }

func (s *stateStore) SetCurrentCampaign(_ context.Context, id string) error {
	if s.currentErr != nil {
		return s.currentErr
	}
	s.current = id

	return nil
}

func (s *stateStore) LoadSession(_ context.Context, campaignID string) (scenes.Session, error) {
	if session, ok := s.sessions[campaignID]; ok {
		return session, nil
	}

	return scenes.Session{CampaignID: campaignID}, nil
}

func (s *stateStore) SaveSession(_ context.Context, session scenes.Session) error {
	if s.sessionErr != nil {
		return s.sessionErr
	}
	if s.sessions == nil {
		s.sessions = map[string]scenes.Session{}
	}
	s.sessions[session.CampaignID] = session

	return nil
}

func (s *stateStore) LoadSceneState(_ context.Context, campaignID, id string) (*scenes.State, error) {
	if st, ok := s.saved[campaignID+"/"+id]; ok {
		return &st, nil
	}

	return nil, scenes.ErrStateNotFound
}

func (s *stateStore) SaveSceneState(_ context.Context, campaignID string, st *scenes.State) error {
	if s.err != nil {
		return s.err
	}
	if err := s.sceneErrs[st.SceneID]; err != nil {
		return err
	}
	s.saved[campaignID+"/"+st.SceneID] = *st
	s.saves++

	return nil
}

type staticRoom struct{ room *devices.Room }

func (r staticRoom) CurrentRoom(context.Context) (*devices.Room, error) { return r.room, nil }

var _ = Describe("SceneService", func() {
	var (
		room   *devices.Room
		states *stateStore
		screen *recordingDriver
		hue    *recordingDriver
		svc    *appscenes.SceneService
	)

	BeforeEach(func(ctx SpecContext) {
		room = devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "lamp", Kind: devices.KindLight, Integration: devices.IntegrationHue})
		Expect(room.Bind("table", "tv")).To(Succeed())
		Expect(room.Bind("ambient", "lamp")).To(Succeed())

		configs := configStore{
			"cave": {
				ID:       "cave",
				Entities: []scenes.Entity{{ID: "troll", Kind: scenes.EntityEnemy, Hidden: true}},
				Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "cave-map"}},
					Lights:  map[string]scenes.LightInstruction{"ambient": {On: true, Brightness: 0.2}},
				},
				Variants: []scenes.Variant{{
					ID: "collapse",
					Instructions: scenes.Instructions{
						Lights: map[string]scenes.LightInstruction{"ambient": {On: true, Brightness: 0.2, Effect: "flicker"}},
					},
				}},
			},
			"road": {
				ID: "road",
				Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "road-map"}},
				},
			},
		}

		states = &stateStore{saved: map[string]scenes.State{}}
		screen = &recordingDriver{integration: devices.IntegrationScreen}
		hue = &recordingDriver{integration: devices.IntegrationHue}
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     &appevents.SceneEvents{},
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil, screen, hue),
		})
		play(ctx, svc, campaign)
	})

	It("instructs bound devices through their driver", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.Active()).To(Equal(scenes.Ref{SceneID: "cave"}))
		Expect(screen.applied).To(HaveLen(1))
		Expect(screen.applied[0].device).To(Equal("tv"))
		Expect(hue.applied).To(HaveLen(1))
	})

	It("only re-instructs changed devices on a variant transition", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.SetVariant(ctx, "collapse")
		Expect(err).ToNot(HaveOccurred())

		Expect(screen.applied).To(HaveLen(1))
		Expect(hue.applied).To(HaveLen(2))
		Expect(hue.applied[1].instruction).To(Equal(scenes.LightInstruction{On: true, Brightness: 0.2, Effect: "flicker"}))
	})

	It("dispatches live adjustments", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.Adjust(ctx, scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {On: false}}})
		Expect(err).ToNot(HaveOccurred())

		Expect(hue.applied).To(HaveLen(2))
		Expect(hue.applied[1].instruction).To(Equal(scenes.LightInstruction{On: false}))
	})

	It("instructs only the adjusted target, keeping the rest of its instruction", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "collapse")
		Expect(err).ToNot(HaveOccurred())
		_, err = svc.ApplyAdjustment(ctx, scenes.LightAdjustment{Target: "ambient", Brightness: new(0.05)})
		Expect(err).ToNot(HaveOccurred())

		Expect(screen.applied).To(HaveLen(1))
		Expect(hue.applied).To(HaveLen(2))
		Expect(hue.applied[1].instruction).To(Equal(scenes.LightInstruction{On: true, Brightness: 0.05, Effect: "flicker"}))

		_, err = svc.ClearAdjustment(ctx, devices.KindLight, "ambient")
		Expect(err).ToNot(HaveOccurred())
		Expect(hue.applied[2].instruction).To(Equal(scenes.LightInstruction{On: true, Brightness: 0.2, Effect: "flicker"}))
	})

	It("saves state on load and exit, and restores it on the next load", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "collapse")
		Expect(err).ToNot(HaveOccurred())
		Expect(states.saved).To(HaveKey(campaign+"/cave"), "saved on load")

		_, err = svc.Adjust(ctx, scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {On: false}}})
		Expect(err).ToNot(HaveOccurred())

		_, err = svc.Activate(ctx, "road", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(states.saved[campaign+"/cave"].VariantID).To(Equal("collapse"))
		Expect(states.saved[campaign+"/cave"].Overrides.Lights).To(HaveKey("ambient"), "saved on exit")

		_, err = svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(svc.Active()).To(Equal(scenes.Ref{SceneID: "cave", VariantID: "collapse"}), "restored")
		Expect(hue.applied[len(hue.applied)-1].instruction).To(Equal(scenes.LightInstruction{On: false}))
	})

	It("saves state on exit", func(ctx SpecContext) {
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		saves := states.saves

		Expect(svc.Exit(ctx)).To(Succeed())
		Expect(states.saves).To(Equal(saves + 1))
		Expect(svc.Active().IsZero()).To(BeTrue())
	})

	It("requires an active scene for variant switches", func(ctx SpecContext) {
		_, err := svc.SetVariant(ctx, "collapse")
		Expect(err).To(MatchError(appscenes.ErrNoActiveScene))
	})

	It("reports devices without a driver", func(ctx SpecContext) {
		room.AddDevice(&devices.Device{ID: "strip", Kind: devices.KindLight, Integration: devices.IntegrationMatter})
		Expect(room.Bind("ambient", "strip")).To(Succeed())

		change, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred(), "the scene is active regardless")
		Expect(change.Transition.To.SceneID).To(Equal("cave"))
		Expect(change.DeviceErrors).To(ConsistOf(MatchError(appscenes.ErrNoDriver)))
		Expect(hue.applied).To(HaveLen(1), "other devices are still instructed")
	})
})

func (s *stateStore) DeleteScene(context.Context, string) error { return nil }
