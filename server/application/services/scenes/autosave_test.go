package scenes_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel/codes"
)

// copyingStates keeps scene states serialized, as a database does: what changes after a save isn't in it. The autosaver
// writes from a goroutine of its own.
type copyingStates struct {
	stateStore // For the sessions

	mu     sync.Mutex
	states map[string][]byte // Per campaign and scene
	writes int
	fail   int // How many of the next saves fail
}

func (s *copyingStates) LoadSceneState(_ context.Context, campaignID, sceneID string) (*scenes.State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, ok := s.states[campaignID+"/"+sceneID]
	if !ok {
		return nil, scenes.ErrStateNotFound
	}
	state := &scenes.State{}

	return state, json.Unmarshal(data, state)
}

func (s *copyingStates) SaveSceneState(_ context.Context, campaignID string, state *scenes.State) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.fail > 0 {
		s.fail--

		return errors.New("the database is gone")
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	s.states[campaignID+"/"+state.SceneID] = data
	s.writes++

	return nil
}

func (s *copyingStates) written() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.writes
}

func (s *copyingStates) failNext(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.fail = n
}

// position is where the saved state has the entity, nil when it wasn't moved or nothing was saved.
func (s *copyingStates) position(campaignID, sceneID, entityID string) *vectors.Vector2D {
	state, err := s.LoadSceneState(context.Background(), campaignID, sceneID) //nolint:forbidigo // Reads memory, polled after the spec context
	if err != nil {
		return nil
	}

	return state.Entities[entityID].Position
}

var _ = Describe("Autosaver", func() {
	var (
		states *copyingStates
		svc    *appscenes.SceneService
		bus    *appevents.EventBus
	)

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		configs := configStore{
			"cave": {ID: "cave", Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer}}},
		}
		states = &copyingStates{states: map[string][]byte{}}
		bus = appevents.NewEventBus()
		svc = appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
			Configs:    configs,
			States:     states,
			Sessions:   sessions(states),
			Events:     bus.Scenes,
			Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
			Dispatcher: appscenes.NewDispatcher(staticRoom{room}, nil),
		})
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
	})

	// watch starts saving, after the activation so its own save isn't counted
	watch := func(delay time.Duration) *appscenes.Autosaver {
		saver := appscenes.NewAutosaver(svc, delay)
		bus.Scenes.AfterLiveChange.Register(saver.SceneChanged)
		DeferCleanup(saver.BeforeShutdown)

		return saver
	}
	move := func(ctx context.Context, x float64) {
		GinkgoHelper()
		_, err := svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: x})
		Expect(err).ToNot(HaveOccurred())
	}
	saved := func() *vectors.Vector2D { return states.position(campaign, "cave", "hero") }

	It("saves the state shortly after a change", func(ctx SpecContext) {
		watch(10 * time.Millisecond)

		move(ctx, 3)

		Eventually(saved).Should(Equal(&vectors.Vector2D{X: 3}))
	})

	It("writes a burst of changes once", func(ctx SpecContext) {
		watch(200 * time.Millisecond)
		before := states.written()

		for x := range 50 {
			move(ctx, float64(x))
		}

		Expect(states.written()).To(Equal(before))
		Eventually(states.written).Should(Equal(before + 1))
		Consistently(states.written, "300ms").Should(Equal(before + 1))
		Expect(saved()).To(Equal(&vectors.Vector2D{X: 49}))
	})

	It("saves while the changes keep coming", func(ctx SpecContext) {
		watch(20 * time.Millisecond)
		before := states.written()

		x := 0.0
		Eventually(func() int {
			x++
			move(ctx, x)

			return states.written()
		}).WithPolling(2 * time.Millisecond).Should(BeNumerically(">=", before+3))
	})

	It("tries again when saving fails", func(ctx SpecContext) {
		watch(10 * time.Millisecond)
		states.failNext(2)
		exporter.Reset()

		move(ctx, 3)

		Eventually(saved).Should(Equal(&vectors.Vector2D{X: 3}))
		Expect(spanNamed("scenes.Autosave").Status.Code).To(Equal(codes.Error))
	})

	It("saves nothing more once it is shut down", func(ctx SpecContext) {
		saver := watch(200 * time.Millisecond)
		before := states.written()
		move(ctx, 3)

		Expect(saver.BeforeShutdown(ctx)).To(Succeed())
		move(ctx, 4)

		Consistently(states.written, "400ms").Should(Equal(before))
	})

	It("saves nothing under another campaign when that is switched to", func(ctx SpecContext) {
		watch(20 * time.Millisecond)
		move(ctx, 3)

		play(ctx, svc, "other")
		left := states.written()

		Consistently(states.written, "100ms").Should(Equal(left))
		Expect(saved()).To(Equal(&vectors.Vector2D{X: 3}))
		_, err := states.LoadSceneState(ctx, "other", "cave")
		Expect(err).To(MatchError(scenes.ErrStateNotFound))
	})
})
