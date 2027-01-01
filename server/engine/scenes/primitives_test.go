package scenes_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

var _ = Describe("Primitives", func() {
	defs := scenes.Definitions{
		Bars: []scenes.BarDefinition{
			{ID: "hp", Name: "HP", Visibility: scenes.BarOwner},
			{ID: "mood", Name: "Mood", Visibility: scenes.BarEveryone},
		},
		Conditions: []scenes.ConditionDefinition{{ID: "p", Name: "Poisoned", Icon: "poison"}},
	}
	everyone := func(v scenes.BarVisibility) bool { return v == scenes.BarEveryone }

	It("removes a condition once its rounds have passed", func() {
		var values scenes.EntityValues
		Expect(values.SetCondition("p", 2)).To(Succeed())

		Expect(values.NextRound()).To(BeTrue())
		Expect(values.Conditions).To(HaveKeyWithValue("p", 1))
		Expect(values.NextRound()).To(BeTrue())
		Expect(values.Conditions).ToNot(HaveKey("p"))
	})

	It("keeps a condition without a counter", func() {
		var values scenes.EntityValues
		Expect(values.SetCondition("p", 0)).To(Succeed())

		Expect(values.NextRound()).To(BeFalse())
		Expect(values.Conditions).To(HaveKey("p"))
	})

	It("shows only the bars the viewer may see, and nothing that is no longer defined", func() {
		values := scenes.EntityValues{
			Bars:       map[string]scenes.BarValue{"hp": {Current: 3, Max: 9}, "mood": {Current: 1, Max: 1}, "gone": {}},
			Conditions: map[string]int{"gone": 0, "p": 2},
		}

		shown := defs.Show(values, everyone)

		Expect(shown.Bars).To(HaveLen(1))
		Expect(shown.Bars[0].ID).To(Equal("mood"))
		Expect(shown.Conditions).To(ConsistOf(scenes.ShownCondition{ID: "p", Name: "Poisoned", Icon: "poison", Rounds: 2}))
	})

	It("refuses values out of range", func() {
		var values scenes.EntityValues

		Expect(values.SetCondition("p", -1)).To(MatchError(scenes.ErrInvalidValue))
		Expect(values.SetBar("hp", scenes.BarValue{Max: -1})).To(MatchError(scenes.ErrInvalidValue))
	})

	It("refuses definitions without a name, a known visibility or with a repeated id", func() {
		Expect(defs.Check()).To(Succeed())
		for _, bad := range []scenes.Definitions{
			{Bars: []scenes.BarDefinition{{ID: "a", Name: " ", Visibility: scenes.BarGM}}},
			{Bars: []scenes.BarDefinition{{ID: "a", Name: "A", Visibility: "nobody"}}},
			{Bars: []scenes.BarDefinition{{ID: "a", Name: "A", Visibility: scenes.BarGM}}, Conditions: []scenes.ConditionDefinition{{ID: "a", Name: "B", Icon: "x"}}},
			{Conditions: []scenes.ConditionDefinition{{ID: "a", Name: "B", Icon: "../x"}}},
		} {
			Expect(bad.Check()).To(MatchError(scenes.ErrInvalidDefinition))
		}
	})

	It("keeps no values in the state of an entity that is linked to a character", func() {
		state := &scenes.State{Entities: map[string]scenes.EntityState{"a": {CharacterID: "c"}, "b": {}}}
		set := func(v *scenes.EntityValues) error { return v.SetCondition("p", 1) }

		Expect(state.ChangeValues("a", set)).To(MatchError(scenes.ErrEntityLinked))
		Expect(state.ChangeValues("b", set)).To(Succeed())
		state.NextRound()

		Expect(state.Values["b"].Conditions).To(BeEmpty())
	})
})
