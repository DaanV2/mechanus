package lights_test

import (
	"context"
	"errors"
	"sync"

	appdevices "github.com/DaanV2/mechanus/server/application/services/devices"
	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/color"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakeProvider struct {
	lock    sync.Mutex
	lights  []lights.Light
	listErr error
	setErr  error
	set     map[string]lights.Action
}

func (f *fakeProvider) Integration() string { return devices.IntegrationHue }

func (f *fakeProvider) Lights(context.Context) ([]lights.Light, error) {
	f.lock.Lock()
	defer f.lock.Unlock()

	return f.lights, f.listErr
}

func (f *fakeProvider) Set(_ context.Context, id string, action lights.Action) error {
	f.lock.Lock()
	defer f.lock.Unlock()

	f.set[id] = action

	return f.setErr
}

type staticRoom struct{ room *devices.Room }

func (s staticRoom) CurrentRoom(context.Context) (*devices.Room, error) { return s.room, nil }

var _ = Describe("Driver", func() {
	var (
		provider *fakeProvider
		device   *devices.Device
		tracked  appscenes.OutputDriver
		monitor  *appdevices.Monitor
	)

	red := scenes.LightInstruction{On: true, Color: "#ff0000", Brightness: 0.4}

	BeforeEach(func() {
		provider = &fakeProvider{
			lights: []lights.Light{{
				ID: "7", Reachable: true,
				Capabilities: []lights.Capability{lights.CapabilityBrightness, lights.CapabilityColor},
			}},
			set: map[string]lights.Action{},
		}
		device = &devices.Device{
			ID: "lamp", Kind: devices.KindLight, Integration: devices.IntegrationHue,
			Config: map[string]string{applights.DeviceConfigLight: "7"},
		}
		room := devices.NewRoom("room", "Room")
		room.AddDevice(device)
		monitor = appdevices.NewMonitor(staticRoom{room}, 0)
		tracked = monitor.Track(applights.NewDriver(provider))
	})

	apply := func(ctx context.Context, ins scenes.Instruction) error {
		return tracked.Apply(ctx, scenes.Ref{SceneID: "tavern"}, "ambient", device, ins)
	}

	status := func(ctx context.Context) devices.Status {
		all, err := monitor.Statuses(ctx)
		Expect(err).ToNot(HaveOccurred())
		Expect(all).To(HaveLen(1))

		return all[0]
	}

	It("sets the light the device names", func(ctx SpecContext) {
		Expect(apply(ctx, red)).To(Succeed())
		Expect(provider.set).To(Equal(map[string]lights.Action{
			"7": {On: true, Brightness: new(0.4), Color: &color.RGB{R: 255}},
		}))
		Expect(status(ctx).State).To(Equal(devices.StateOnline))
	})

	It("ignores instructions that are not for lights", func(ctx SpecContext) {
		Expect(apply(ctx, scenes.MusicInstruction{Action: scenes.MusicPlay})).To(Succeed())
		Expect(provider.set).To(BeEmpty())
	})

	DescribeTable("a device without a usable light fails and is offline with the reason",
		func(ctx SpecContext, config map[string]string, reason error) {
			device.Config = config
			Expect(apply(ctx, red)).To(MatchError(reason))
			Expect(provider.set).To(BeEmpty())

			s := status(ctx)
			Expect(s.State).To(Equal(devices.StateOffline))
			Expect(s.Error).To(ContainSubstring(reason.Error()))
		},
		Entry("none named", map[string]string(nil), applights.ErrNoLight),
		Entry("unknown", map[string]string{applights.DeviceConfigLight: "9"}, applights.ErrLightNotFound),
	)

	It("is offline while the light is unreachable", func(ctx SpecContext) {
		provider.lights[0].Reachable = false

		s := status(ctx)
		Expect(s.State).To(Equal(devices.StateOffline))
		Expect(s.Error).To(Equal(applights.ErrUnreachable.Error()))
	})

	It("is offline while the integration cannot be reached", func(ctx SpecContext) {
		provider.listErr = errors.New("bridge is gone")

		Expect(apply(ctx, red)).To(MatchError(provider.listErr))
		Expect(status(ctx).Error).To(ContainSubstring("bridge is gone"))
	})

	It("returns what the provider could not do", func(ctx SpecContext) {
		provider.setErr = errors.New("too fast")
		Expect(apply(ctx, red)).To(MatchError(provider.setErr))
	})
})
