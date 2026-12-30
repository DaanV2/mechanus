package lights_test

import (
	"math"
	"time"

	"github.com/DaanV2/mechanus/server/engine/lights"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Fit", func() {
	ins := scenes.LightInstruction{On: true, Color: "#ff0000", Brightness: 0.4, Effect: "candle", Fade: time.Second}

	full := &lights.Light{
		Capabilities: []lights.Capability{
			lights.CapabilityBrightness, lights.CapabilityColor, lights.CapabilityColorTemperature,
			lights.CapabilityFade, lights.CapabilityEffects,
		},
		Effects: []string{"candle"},
	}

	with := func(capabilities ...lights.Capability) *lights.Light {
		return &lights.Light{Capabilities: capabilities}
	}

	It("gives a light that can do everything all of the instruction", func() {
		action, missing, err := lights.Fit(&ins, full)
		Expect(err).ToNot(HaveOccurred())
		Expect(missing).To(BeEmpty())
		Expect(action).To(Equal(lights.Action{
			On: true, Brightness: new(0.4), Color: &lights.RGB{R: 255}, Effect: "candle", Fade: time.Second,
		}))
	})

	It("only turns a plain switch on, and names what is missing", func() {
		action, missing, err := lights.Fit(&ins, with())
		Expect(err).ToNot(HaveOccurred())
		Expect(action).To(Equal(lights.Action{On: true}))
		Expect(missing).To(ConsistOf(
			lights.CapabilityFade, lights.CapabilityBrightness, lights.CapabilityColor, lights.CapabilityEffects,
		))
	})

	It("misses nothing on a switch that is told to be fully on", func() {
		_, missing, err := lights.Fit(&scenes.LightInstruction{On: true, Brightness: 1}, with())
		Expect(err).ToNot(HaveOccurred())
		Expect(missing).To(BeEmpty())
	})

	DescribeTable("turns the light off, keeping only the fade",
		func(off scenes.LightInstruction) {
			off.Color, off.Effect, off.Fade = "#ff0000", "candle", time.Second
			action, _, err := lights.Fit(&off, full)
			Expect(err).ToNot(HaveOccurred())
			Expect(action).To(Equal(lights.Action{Fade: time.Second}))
		},
		Entry("when it is off", scenes.LightInstruction{Brightness: 0.5}),
		Entry("at brightness 0", scenes.LightInstruction{On: true}),
		Entry("at a brightness that is not a number", scenes.LightInstruction{On: true, Brightness: math.NaN()}),
	)

	It("leaves the colour alone without one", func() {
		action, _, err := lights.Fit(&scenes.LightInstruction{On: true, Brightness: 1}, full)
		Expect(err).ToNot(HaveOccurred())
		Expect(action.Color).To(BeNil())
		Expect(action.Temperature).To(BeNil())
		Expect(action.Effect).To(BeEmpty())
	})

	It("leaves out an effect the light does not have", func() {
		action, missing, err := lights.Fit(&scenes.LightInstruction{On: true, Brightness: 1, Effect: "lightning"}, full)
		Expect(err).ToNot(HaveOccurred())
		Expect(action.Effect).To(BeEmpty())
		Expect(missing).To(ConsistOf(lights.CapabilityEffects))
	})

	It("turns a colour into a white temperature for a light without colour", func() {
		action, missing, err := lights.Fit(&scenes.LightInstruction{On: true, Brightness: 1, Color: "#ffaa55"},
			with(lights.CapabilityBrightness, lights.CapabilityColorTemperature))
		Expect(err).ToNot(HaveOccurred())
		Expect(missing).To(BeEmpty())
		Expect(action.Color).To(BeNil())
		Expect(*action.Temperature).To(BeNumerically("~", 2600, 300))
	})

	It("refuses a colour it cannot read", func() {
		_, _, err := lights.Fit(&scenes.LightInstruction{On: true, Brightness: 1, Color: "red"}, full)
		Expect(err).To(MatchError(lights.ErrInvalidColor))
	})
})

var _ = Describe("RGB", func() {
	DescribeTable("temperature",
		func(hex string, low, high int) {
			color, err := lights.ParseColor(hex)
			Expect(err).ToNot(HaveOccurred())
			kelvin, ok := color.Temperature()
			Expect(ok).To(BeTrue())
			Expect(kelvin).To(BeNumerically(">=", low))
			Expect(kelvin).To(BeNumerically("<=", high))
		},
		Entry("red is the warmest", "#ff0000", lights.MinTemperature, lights.MinTemperature),
		Entry("white is cool", "#ffffff", 6200, lights.MaxTemperature),
		Entry("blue is the coolest", "#3344aa", lights.MaxTemperature, lights.MaxTemperature),
	)

	It("has no temperature for black", func() {
		_, ok := lights.RGB{}.Temperature()
		Expect(ok).To(BeFalse())
	})

	DescribeTable("refuses what is not a hex code",
		func(hex string) {
			_, err := lights.ParseColor(hex)
			Expect(err).To(MatchError(lights.ErrInvalidColor))
		},
		Entry("empty", ""),
		Entry("short", "#fff"),
		Entry("no hash", "ff00000"),
		Entry("not hex", "#gg0000"),
		Entry("signed", "#+f0000"),
	)
})
