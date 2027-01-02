package scenes_test

import (
	"context"
	"errors"
	"sync"
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// databaseRoom refuses a request that ended, as the database behind the room does.
type databaseRoom struct{ staticRoom }

func (r databaseRoom) CurrentRoom(ctx context.Context) (*devices.Room, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return r.staticRoom.CurrentRoom(ctx)
}

// The behaviour towards the GM and the devices is in tests/component/infrastructure/slow_devices_test.go.
var _ = Describe("Sending to slow devices", func() {
	var (
		lights  *flakyDriver
		screen  *flakyDriver
		live    *recordingBattleMaps
		release map[string]chan struct{}
		svc     *appscenes.SceneService
		calls   sync.WaitGroup
		create  func() *appscenes.SceneService // As after a restart: with the same stores and devices

		eventLock sync.Mutex
		bus       *appevents.EventBus
		events    []string // Variants, in the order the hooks were called
	)

	inBackground := func(ctx context.Context, call func(context.Context) error) {
		ctx = context.WithoutCancel(ctx)
		calls.Go(func() {
			defer GinkgoRecover()
			Expect(call(ctx)).To(Succeed())
		})
	}
	variant := func(id string) func(context.Context) error {
		return func(ctx context.Context) error { return allErrors(svc.SetVariant(ctx, id)) }
	}
	called := func() []string {
		eventLock.Lock()
		defer eventLock.Unlock()

		return append([]string{}, events...)
	}
	// block makes a device wait until it is released.
	block := func(driver *flakyDriver, deviceID string) {
		driver.lock.Lock()
		defer driver.lock.Unlock()
		release[deviceID] = make(chan struct{})
		driver.blocked[deviceID] = release[deviceID]
	}
	letGo := func(deviceID string) {
		if c := release[deviceID]; c != nil {
			close(c)
			delete(release, deviceID)
		}
	}

	BeforeEach(func(ctx SpecContext) {
		room := devices.NewRoom("room", "Living room")
		room.AddDevice(&devices.Device{ID: "tv", Kind: devices.KindScreen, Integration: devices.IntegrationScreen})
		room.AddDevice(&devices.Device{ID: "lamp", Kind: devices.KindLight, Integration: devices.IntegrationHue})
		Expect(room.Bind("table", "tv")).To(Succeed())
		Expect(room.Bind("ambient", "lamp")).To(Succeed())
		configs := configStore{"cave": {
			ID:       "cave",
			Entities: []scenes.Entity{{ID: "hero", Kind: scenes.EntityPlayer}},
			Instructions: scenes.Instructions{
				Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "cave-map"}},
				Lights:  map[string]scenes.LightInstruction{"ambient": {On: true}},
			},
			Variants: []scenes.Variant{
				{ID: "dark", Instructions: scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {}}}},
				{ID: "flooded", Instructions: scenes.Instructions{
					Screens: map[string]scenes.ScreenInstruction{"table": {View: scenes.ViewBattleMap, Asset: "flooded-map"}},
					Lights:  map[string]scenes.LightInstruction{"ambient": {}}, // As in dark: only the screen changes
				}},
			},
		}}

		release = map[string]chan struct{}{}
		lights = &flakyDriver{integration: devices.IntegrationHue, blocked: map[string]chan struct{}{}}
		screen = &flakyDriver{integration: devices.IntegrationScreen, blocked: map[string]chan struct{}{}}
		live = &recordingBattleMaps{}
		states := &stateStore{saved: map[string]scenes.State{}}
		create = func() *appscenes.SceneService {
			bus = appevents.NewEventBus()

			return appscenes.NewSceneService(&appscenes.SceneServiceDependencies{
				Configs:    configs,
				States:     states,
				Sessions:   sessions(states),
				Events:     bus.Scenes,
				Composer:   appscenes.NewComposer(nil, nil, nil, nil, nil),
				Dispatcher: appscenes.NewDispatcher(databaseRoom{staticRoom{room}}, []appscenes.BattleMapDriver{live}, screen, lights),
			})
		}
		svc = create()
		play(ctx, svc, campaign)
		_, err := svc.Activate(ctx, "cave", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 1}))).To(Succeed())

		events = nil
		bus.Scenes.AfterSceneChange.Register(func(_ context.Context, t *scenes.Transition) {
			eventLock.Lock()
			defer eventLock.Unlock()
			events = append(events, t.To.VariantID)
		})
		DeferCleanup(func() {
			letGo("tv")
			letGo("lamp")
			calls.Wait()
		})
	})

	It("doesn't let a moved token overtake the map it is on", func(ctx SpecContext) {
		block(screen, "tv")
		inBackground(ctx, variant("flooded"))
		Eventually(svc.Active).Should(HaveField("VariantID", "flooded"))
		inBackground(ctx, func(ctx context.Context) error { return allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2})) })
		Eventually(func() float64 { return svc.Snapshot(ctx).Scene.Entities[0].Position.X }).Should(Equal(2.0))

		updates := func() []liveUpdate {
			live.lock.Lock()
			defer live.lock.Unlock()

			return append([]liveUpdate{}, live.updates...)
		}
		Consistently(updates, "50ms").Should(BeEmpty())
		letGo("tv")
		Eventually(updates).Should(HaveLen(1))
	}, NodeTimeout(5*time.Second))

	It("returns the errors of the devices of the change itself only", func(ctx SpecContext) {
		block(lights, "lamp")
		lights.setErr(errors.New("bridge is gone"))
		failed := make(chan error, 1)
		inBackground(ctx, func(ctx context.Context) error {
			failed <- variant("dark")(ctx)

			return nil
		})
		Eventually(svc.Active).Should(HaveField("VariantID", "dark"))

		Expect(variant("flooded")(ctx)).To(Succeed())
		letGo("lamp")
		Eventually(failed).Should(Receive(MatchError(ContainSubstring("bridge is gone"))))
	}, NodeTimeout(5*time.Second))

	It("calls the scene change hooks in the order of the changes, without the later change waiting", func(ctx SpecContext) {
		block(lights, "lamp")
		inBackground(ctx, variant("dark"))
		Eventually(svc.Active).Should(HaveField("VariantID", "dark"))

		Expect(variant("flooded")(ctx)).To(Succeed())
		Expect(called()).To(BeEmpty(), "the lamp still handles the first change")

		letGo("lamp")
		Eventually(called).Should(Equal([]string{"dark", "flooded"}))
	}, NodeTimeout(5*time.Second))

	It("includes the wait for earlier work in the span", func(ctx SpecContext) {
		block(lights, "lamp")
		inBackground(ctx, variant("dark"))
		Eventually(svc.Active).Should(HaveField("VariantID", "dark"))
		exporter.Reset()
		inBackground(ctx, variant("")) // The default: lamp on again
		Eventually(svc.Active).Should(HaveField("VariantID", ""))

		time.Sleep(30 * time.Millisecond)
		letGo("lamp")
		calls.Wait()
		for _, span := range exporter.GetSpans() {
			if span.Name == "scenes.Dispatch" {
				Expect(span.EndTime.Sub(span.StartTime)).To(BeNumerically(">=", 25*time.Millisecond))
			}
		}
		Expect(spanNamed("scenes.Dispatch").Name).ToNot(BeEmpty())
	}, NodeTimeout(5*time.Second))

	It("tells the devices of a change whose request ended before they were looked up", func(specCtx SpecContext) {
		ctx, cancel := context.WithCancel(specCtx)
		cancel()

		Expect(allErrors(svc.MoveEntity(ctx, "hero", vectors.Vector2D{X: 2}))).To(Succeed())
		Expect(live.updates).To(HaveLen(1))

		lights.applied = nil
		Expect(variant("dark")(ctx)).To(Succeed())
		Expect(lights.applied).To(HaveLen(1))
		Expect(called()).To(Equal([]string{"dark"}))
	})

	It("doesn't keep the server from starting", func(specCtx SpecContext) {
		block(lights, "lamp")
		svc = create()
		bus.Scenes.AfterSceneChange.Register(func(_ context.Context, t *scenes.Transition) {
			eventLock.Lock()
			defer eventLock.Unlock()
			events = append(events, t.To.SceneID)
		})

		ctx, logs := util_test.CaptureLogs(specCtx)
		ctx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		defer cancel()
		Expect(svc.AfterInitialize(ctx)).To(Succeed())
		Expect(logs.Lines()).To(ContainElement(And(HaveKeyWithValue("level", "warn"), HaveKeyWithValue("campaignId", campaign))))

		Expect(called()).To(BeEmpty())
		letGo("lamp")
		Eventually(called).Should(Equal([]string{"cave"}), "the event follows once the device is done")
	}, NodeTimeout(5*time.Second))

	Describe("at shutdown", func() {
		It("saves the scene and waits until the devices are done", func(ctx SpecContext) {
			block(lights, "lamp")
			inBackground(ctx, variant("dark"))
			Eventually(svc.Active).Should(HaveField("VariantID", "dark"))

			stopped := make(chan error, 1)
			inBackground(ctx, func(ctx context.Context) error {
				stopped <- svc.BeforeShutdown(ctx)

				return nil
			})
			Eventually(svc.Active).Should(BeZero())
			Consistently(stopped, "50ms").ShouldNot(Receive())

			letGo("lamp")
			Eventually(stopped).Should(Receive(BeNil()))
		}, NodeTimeout(5*time.Second))

		It("gives up with a warning when a device takes too long", func(specCtx SpecContext) {
			block(lights, "lamp")
			inBackground(specCtx, variant("dark"))
			Eventually(svc.Active).Should(HaveField("VariantID", "dark"))

			ctx, logs := util_test.CaptureLogs(specCtx)
			ctx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
			defer cancel()
			Expect(svc.BeforeShutdown(ctx)).To(Succeed())
			Expect(logs.Lines()).To(ContainElement(And(
				HaveKeyWithValue("level", "warn"), HaveKeyWithValue("msg", ContainSubstring("instructions waiting")),
			)))
			Expect(svc.Active()).To(BeZero(), "saved and left")
		}, NodeTimeout(5*time.Second))
	})
})
