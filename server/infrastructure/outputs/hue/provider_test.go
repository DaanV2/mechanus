package hue_test

import (
	"context"
	"time"

	applights "github.com/DaanV2/mechanus/server/application/services/lights"
	"github.com/DaanV2/mechanus/server/engine/color"
	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/infrastructure/outputs/hue"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Provider", func() {
	var (
		b        *bridge
		provider *hue.Provider
		key      string
	)

	red := &color.RGB{R: 255}
	half := 0.4

	BeforeEach(func() {
		b = newBridge()
		key = appKey
	})

	JustBeforeEach(func(ctx SpecContext) {
		var err error
		provider, err = hue.NewProvider(&hue.Config{Bridge: b.address(), AppKey: key},
			hue.WithHTTPClient(b.server.Client()), hue.WithRefreshInterval(time.Millisecond*20))
		Expect(err).ToNot(HaveOccurred())
		Expect(provider.AfterInitialize(ctx)).To(Succeed())
	})

	AfterEach(func(ctx SpecContext) {
		Expect(provider.AfterShutDown(ctx)).To(Succeed())
		b.server.Close()
	})

	listed := func(ctx context.Context) map[string]lights.Light {
		all, err := provider.Lights(ctx)
		Expect(err).ToNot(HaveOccurred())
		byID := map[string]lights.Light{}
		for _, l := range all {
			byID[l.ID] = l
		}

		return byID
	}

	set := func(ctx context.Context, id string, action lights.Action) []command {
		Expect(listed(ctx)).To(HaveKey(id))
		before := len(b.received())
		Expect(provider.Set(ctx, id, action)).To(Succeed())

		return b.received()[before:]
	}

	It("lists lights, rooms, zones and areas with what they can do", func(ctx SpecContext) {
		all := listed(ctx)

		Expect(all).To(HaveLen(6))
		Expect(all).ToNot(HaveKey("empty"))
		Expect(all["color"].Effects).To(Equal([]string{"candle", "fire"}))
		Expect(all["white"].Capabilities).To(ConsistOf(
			lights.CapabilityBrightness, lights.CapabilityFade, lights.CapabilityColorTemperature))
		Expect(all["plug"].Capabilities).To(BeEmpty())
		Expect(all["room"].Capabilities).To(ContainElement(lights.CapabilityColor))
		Expect(all["room"].Capabilities).ToNot(ContainElement(lights.CapabilityEffects))
		Expect(all["zone"].Capabilities).ToNot(ContainElement(lights.CapabilityColor))
		Expect(all["area"].Effects).To(Equal([]string{"candle", "fire"}))
	})

	It("sets a light to red at 40% with a fade", func(ctx SpecContext) {
		sent := set(ctx, "color", lights.Action{On: true, Brightness: &half, Color: red, Fade: 1240 * time.Millisecond})

		Expect(sent).To(HaveLen(1))
		Expect(sent[0].Path).To(Equal("light/color"))
		Expect(sent[0].Body).To(HaveKeyWithValue("on", map[string]any{"on": true}))
		Expect(sent[0].Body).To(HaveKeyWithValue("dimming", HaveKeyWithValue("brightness", BeNumerically("~", 40, 0.01))))
		Expect(sent[0].Body).To(HaveKeyWithValue("dynamics", HaveKeyWithValue("duration", BeNumerically("==", 1200))))
		xy := sent[0].Body["color"].(map[string]any)["xy"].(map[string]any)
		Expect(xy["x"]).To(BeNumerically("~", 0.64, 0.01))
		Expect(xy["y"]).To(BeNumerically("~", 0.33, 0.01))
	})

	It("turns a light off without changing anything else", func(ctx SpecContext) {
		sent := set(ctx, "color", lights.Action{})

		Expect(sent).To(HaveLen(1))
		Expect(sent[0].Body).To(Equal(map[string]any{"on": map[string]any{"on": false}}))
	})

	It("keeps a white within the range of the light", func(ctx SpecContext) {
		kelvin := 6500
		sent := set(ctx, "white", lights.Action{On: true, Temperature: &kelvin})

		Expect(sent[0].Body).To(HaveKeyWithValue("color_temperature", HaveKeyWithValue("mirek", BeNumerically("==", 200))))
	})

	It("sends the colour of an effect as its parameter, and stops it again", func(ctx SpecContext) {
		sent := set(ctx, "color", lights.Action{On: true, Color: red, Effect: "fire"})
		Expect(sent[0].Body).ToNot(HaveKey("color"))
		Expect(sent[0].Body["effects_v2"]).To(HaveKeyWithValue("action", SatisfyAll(
			HaveKeyWithValue("effect", "fire"), HaveKey("parameters"))))

		Eventually(func() []string { return listed(ctx)["color"].Effects }).ShouldNot(BeEmpty())
		sent = set(ctx, "color", lights.Action{On: true, Color: red})
		Expect(sent[0].Body).To(HaveKey("color"))
		Expect(sent[0].Body).To(HaveKeyWithValue("effects_v2", map[string]any{
			"action": map[string]any{"effect": "no_effect"}}))
	})

	It("tells a room in one command to its grouped light", func(ctx SpecContext) {
		sent := set(ctx, "room", lights.Action{On: true, Color: red})

		Expect(sent).To(HaveLen(1))
		Expect(sent[0].Path).To(Equal("grouped_light/room-grouped"))
		Expect(sent[0].Body).To(HaveKey("color"))
	})

	Context("with an effect running on a light of a room", func() {
		BeforeEach(func() {
			b.effect = "candle"
		})

		It("stops the effect first", func(ctx SpecContext) {
			sent := set(ctx, "room", lights.Action{})

			Expect(sent).To(HaveLen(2))
			Expect(sent[0].Path).To(Equal("light/color"))
			Expect(sent[0].Body).To(HaveKey("effects_v2"))
			Expect(sent[0].Body).ToNot(HaveKey("on"))
			Expect(sent[1].Path).To(Equal("grouped_light/room-grouped"))
		})
	})

	It("tells every light of an entertainment area what it can do", func(ctx SpecContext) {
		sent := set(ctx, "area", lights.Action{On: true, Color: red})

		Expect(sent).To(HaveLen(2))
		Expect(sent[0].Path).To(Equal("light/color"))
		Expect(sent[0].Body).To(HaveKey("color"))
		Expect(sent[1].Path).To(Equal("light/white"))
		Expect(sent[1].Body).ToNot(HaveKey("color"))
		Expect(sent[1].Body).To(HaveKey("color_temperature"))
	})

	It("leaves effects alone on a light that runs none", func(ctx SpecContext) {
		sent := set(ctx, "color", lights.Action{On: true, Color: red})

		Expect(sent[0].Body).ToNot(HaveKey("effects_v2"))
	})

	It("accepts a command a light may not follow", func(ctx SpecContext) {
		listed(ctx)
		b.set(func() { b.warning = "device (light) has communication issues, command (on) may not have effect" })

		Expect(provider.Set(ctx, "color", lights.Action{On: true})).To(Succeed())
	})

	Context("with a light of a room that refuses to stop its effect", func() {
		BeforeEach(func() {
			b.effect = "candle"
			b.refuse = "light/color"
		})

		It("still changes the room", func(ctx SpecContext) {
			listed(ctx)

			Expect(provider.Set(ctx, "room", lights.Action{On: true})).To(MatchError(hue.ErrBridge))
			Expect(b.received()).To(ContainElement(HaveField("Path", "grouped_light/room-grouped")))
		})
	})

	Context("with a bridge that does not answer", func() {
		BeforeEach(func() {
			b.hang = true
		})

		It("answers a status read that waits during shutdown with an error", func(ctx SpecContext) {
			failed := make(chan error)
			go func() {
				_, err := provider.Lights(ctx)
				failed <- err
			}()

			Expect(provider.AfterShutDown(ctx)).To(Succeed())
			Eventually(failed).Should(Receive(MatchError(hue.ErrNotConnected)))
		})
	})

	It("fails when the bridge carries out only part of a command", func(ctx SpecContext) {
		listed(ctx)
		b.set(func() { b.warning = "device unreachable" })

		err := provider.Set(ctx, "color", lights.Action{On: true})

		Expect(err).To(MatchError(hue.ErrBridge))
		Expect(err.Error()).To(ContainSubstring("device unreachable"))
		Expect(err.Error()).ToNot(ContainSubstring(appKey))
	})

	It("does not know a light the bridge does not have", func(ctx SpecContext) {
		listed(ctx)

		Expect(provider.Set(ctx, "nope", lights.Action{})).To(MatchError(applights.ErrLightNotFound))
	})

	Context("with a disconnected light", func() {
		BeforeEach(func() {
			b.whiteState = "connectivity_issue"
		})

		It("reports it as unreachable, but not the groups with other lights", func(ctx SpecContext) {
			all := listed(ctx)

			Expect(all["white"].Reachable).To(BeFalse())
			Expect(all["zone"].Reachable).To(BeFalse())
			Expect(all["room"].Reachable).To(BeTrue())
		})
	})

	It("reports a bridge that goes down, and recovers", func(ctx SpecContext) {
		listed(ctx)
		b.set(func() { b.down = true })
		Eventually(func() error {
			_, err := provider.Lights(ctx)

			return err
		}).Should(MatchError(hue.ErrNotConnected))

		b.set(func() { b.down = false })
		Eventually(func() error {
			_, err := provider.Lights(ctx)

			return err
		}).Should(Succeed())
	})

	Context("with a wrong app key", func() {
		BeforeEach(func() {
			key = "wrong-key"
		})

		It("is not connected", func(ctx SpecContext) {
			_, err := provider.Lights(ctx)

			Expect(err).To(MatchError(hue.ErrNotConnected))
			Expect(err.Error()).To(ContainSubstring("unauthorized user"))
			Expect(err.Error()).ToNot(ContainSubstring("wrong-key"))
		})
	})
})

var _ = Describe("NewProvider", func() {
	It("refuses an address with a scheme or path", func() {
		for _, address := range []string{"https://192.168.1.20", "192.168.1.20/api", "user@host"} {
			_, err := hue.NewProvider(&hue.Config{Bridge: address, AppKey: appKey})
			Expect(err).To(MatchError(hue.ErrInvalidBridge), address)
		}
	})

	It("does not trust a certificate that the Hue root CAs did not sign", func(ctx SpecContext) {
		b := newBridge()
		defer b.server.Close()
		provider, err := hue.NewProvider(&hue.Config{Bridge: b.address(), AppKey: appKey})
		Expect(err).ToNot(HaveOccurred())
		Expect(provider.AfterInitialize(ctx)).To(Succeed())
		defer func() { Expect(provider.AfterShutDown(ctx)).To(Succeed()) }()

		_, err = provider.Lights(ctx)

		Expect(err).To(MatchError(hue.ErrNotConnected))
		Expect(err.Error()).To(ContainSubstring("x509"))
		Expect(b.received()).To(BeEmpty())
	})
})
