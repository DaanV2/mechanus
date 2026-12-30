package virtual_test

import (
	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/virtual"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Lights", func() {
	It("carries out what a scene says on the light a device names", func(ctx SpecContext) {
		provider := virtual.NewLights()
		driver := applights.NewDriver(provider)
		device := &devices.Device{ID: "lamp", Config: map[string]string{applights.DeviceConfigLight: "dimmable"}}

		Expect(driver.Integration()).To(Equal(devices.IntegrationVirtual))
		Expect(driver.CheckDevice(ctx, device)).To(Succeed())
		Expect(driver.Apply(ctx, scenes.Ref{}, "ambient", device,
			scenes.LightInstruction{On: true, Color: "#ff0000", Brightness: 0.4})).To(Succeed())

		action, ok := provider.Action("dimmable")
		Expect(ok).To(BeTrue())
		Expect(action).To(Equal(lights.Action{On: true, Brightness: new(0.4)}))
	})

	It("has a light of every name in its settings", func(ctx SpecContext) {
		all, err := virtual.NewLights().Lights(ctx)
		Expect(err).ToNot(HaveOccurred())

		ids := make([]string, 0, len(all))
		for _, light := range all {
			ids = append(ids, light.ID)
		}
		Expect(ids).To(Equal([]string{"color", "white", "dimmable", "switch"}))
	})

	It("refuses a light it does not have", func(ctx SpecContext) {
		Expect(virtual.NewLights().Set(ctx, "nope", lights.Action{})).To(MatchError(applights.ErrLightNotFound))
	})
})
