package scenes_test

import (
	"encoding/json"
	"math"

	"github.com/DaanV2/mechanus/server/engine/devices"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func ritual() *scenes.Config {
	return &scenes.Config{
		ID: "ritual",
		Instructions: scenes.Instructions{
			Lights: map[string]*scenes.LightInstruction{"ambient": {On: true, Color: "#ffaa55", Brightness: 0.6, Effect: "candle"}},
			Music:  map[string]*scenes.MusicInstruction{"music": {Action: scenes.MusicPlay, Source: "playlist", Volume: 0.4, Loop: true}},
			Custom: map[string]*scenes.CustomInstruction{"fog": {Payload: json.RawMessage(`{"on":false}`)}},
		},
		Variants: []scenes.Variant{{ID: "night"}},
		Presets: map[string][]scenes.Preset{"fog": {
			{ID: "off", Payload: json.RawMessage(`{ "on": false }`)},
			{ID: "burst", Name: "Fog burst", Payload: json.RawMessage(`{"on":true}`)},
		}},
	}
}

var _ = Describe("adjustments", func() {
	var s *scenes.Scene

	BeforeEach(func() {
		s = load(ritual(), nil)
	})

	targets := func() scenes.Targets {
		GinkgoHelper()
		t, err := s.Targets()
		Expect(err).ToNot(HaveOccurred())

		return t
	}

	It("changes only the given fields of a light, also twice in a row", func() {
		Expect(s.Apply(scenes.LightAdjustment{Target: "ambient", Brightness: new(0.1)})).To(Succeed())
		Expect(s.Apply(scenes.LightAdjustment{Target: "ambient", Color: new("#000000")})).To(Succeed())

		Expect(instructions(s).Lights["ambient"]).To(Equal(scenes.LightInstruction{On: true, Color: "#000000", Brightness: 0.1, Effect: "candle"}))
		Expect(targets().Lights[0].Adjusted).To(BeTrue())
	})

	It("pauses music and keeps its source", func() {
		Expect(s.Apply(scenes.MusicAdjustment{Target: "music", Action: new(scenes.MusicPause)})).To(Succeed())

		Expect(instructions(s).Music["music"]).To(Equal(scenes.MusicInstruction{Action: scenes.MusicPause, Source: "playlist", Volume: 0.4, Loop: true}))
	})

	It("marks the preset whose payload the target has", func() {
		Expect(targets().Custom[0].Presets[0].Active).To(BeTrue(), "the configured payload is the off preset")
		Expect(s.Apply(scenes.PresetAdjustment{PresetID: "burst"})).To(Succeed())

		custom := targets().Custom[0]
		Expect(custom.Adjusted).To(BeTrue())
		Expect(custom.Presets[0].Active).To(BeFalse())
		Expect(custom.Presets[1].Active).To(BeTrue())
		Expect(instructions(s).Custom["fog"].Payload).To(MatchJSON(`{"on":true}`))
	})

	DescribeTable("refuses",
		func(a scenes.Adjustment, expected error) {
			Expect(s.Apply(a)).To(MatchError(expected))
			Expect(s.State.Overrides.IsEmpty()).To(BeTrue(), "nothing changed")
		},
		Entry("a light without an instruction", scenes.LightAdjustment{Target: "music", On: new(false)}, scenes.ErrTargetNotFound),
		Entry("music without an instruction", scenes.MusicAdjustment{Target: "ambient", Volume: new(0.1)}, scenes.ErrTargetNotFound),
		Entry("an unknown preset", scenes.PresetAdjustment{PresetID: "nope"}, scenes.ErrPresetNotFound),
		Entry("a light without changes", scenes.LightAdjustment{Target: "ambient"}, scenes.ErrInvalidAdjustment),
		Entry("music without changes", scenes.MusicAdjustment{Target: "music"}, scenes.ErrInvalidAdjustment),
		Entry("a brightness above 1", scenes.LightAdjustment{Target: "ambient", Brightness: new(1.5)}, scenes.ErrInvalidAdjustment),
		Entry("a brightness that is no number", scenes.LightAdjustment{Target: "ambient", Brightness: new(math.NaN())}, scenes.ErrInvalidAdjustment),
		Entry("a named colour", scenes.LightAdjustment{Target: "ambient", Color: new("red")}, scenes.ErrInvalidAdjustment),
		Entry("a negative volume", scenes.MusicAdjustment{Target: "music", Volume: new(-0.1)}, scenes.ErrInvalidAdjustment),
		Entry("stopping music", scenes.MusicAdjustment{Target: "music", Action: new(scenes.MusicStop)}, scenes.ErrInvalidAdjustment),
	)

	It("drops the adjustment of one target", func() {
		Expect(s.Apply(scenes.LightAdjustment{Target: "ambient", On: new(false)})).To(Succeed())
		Expect(s.Apply(scenes.MusicAdjustment{Target: "music", Volume: new(1.0)})).To(Succeed())

		Expect(s.ClearAdjustment(devices.KindLight, "ambient")).To(Succeed())

		Expect(instructions(s).Lights["ambient"].On).To(BeTrue())
		Expect(instructions(s).Music["music"].Volume).To(Equal(1.0))
	})

	It("cannot drop screen adjustments", func() {
		Expect(s.ClearAdjustment(devices.KindScreen, "table")).To(MatchError(scenes.ErrInvalidAdjustment))
	})

	It("keeps adjustments when the active variant is chosen again, and drops them on a switch", func() {
		Expect(s.Apply(scenes.LightAdjustment{Target: "ambient", On: new(false)})).To(Succeed())

		Expect(s.SetVariant("")).To(Succeed())
		Expect(instructions(s).Lights["ambient"].On).To(BeFalse())

		Expect(s.SetVariant("night")).To(Succeed())
		Expect(instructions(s).Lights["ambient"].On).To(BeTrue())
	})

	DescribeTable("rejects presets that cannot be used",
		func(presets map[string][]scenes.Preset) {
			cfg := ritual()
			cfg.Presets = presets
			Expect(cfg.ValidatePresets()).To(MatchError(scenes.ErrInvalidPreset))
		},
		Entry("an unknown target", map[string][]scenes.Preset{"smoke": {{ID: "a", Payload: json.RawMessage(`1`)}}}),
		Entry("no id", map[string][]scenes.Preset{"fog": {{Payload: json.RawMessage(`1`)}}}),
		Entry("no payload", map[string][]scenes.Preset{"fog": {{ID: "a"}}}),
		Entry("an id used twice", map[string][]scenes.Preset{"fog": {
			{ID: "a", Payload: json.RawMessage(`1`)}, {ID: "a", Payload: json.RawMessage(`2`)},
		}}),
	)

	It("accepts presets of a target only a variant instructs", func() {
		cfg := ritual()
		cfg.Variants[0].Instructions.Custom = map[string]*scenes.CustomInstruction{"smoke": {Payload: json.RawMessage(`1`)}}
		cfg.Presets["smoke"] = []scenes.Preset{{ID: "puff", Payload: json.RawMessage(`2`)}}

		Expect(cfg.ValidatePresets()).To(Succeed())
	})
})
