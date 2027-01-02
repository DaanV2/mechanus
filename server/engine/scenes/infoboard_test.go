package scenes_test

import (
	"encoding/json"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Info board handout", func() {
	const handout = "from-the-file"

	load := func() *scenes.Scene {
		GinkgoHelper()
		scene, err := scenes.Load(&scenes.Config{
			ID: "hall",
			Instructions: scenes.Instructions{Screens: map[string]*scenes.ScreenInstruction{
				"wall": {View: scenes.ViewInfoBoard, Handout: handout},
			}},
		}, nil)
		Expect(err).ToNot(HaveOccurred())

		return scene
	}
	shown := func(s *scenes.Scene) string {
		GinkgoHelper()
		ins, err := s.Instructions()
		Expect(err).ToNot(HaveOccurred())

		return ins.Screens["wall"].Handout
	}

	It("follows the scene file until the GM picks another or none", func() {
		scene := load()
		Expect(shown(scene)).To(Equal(handout))

		picked := "picked"
		scene.State.Handout = &picked
		Expect(shown(scene)).To(Equal(picked))

		none := ""
		scene.State.Handout = &none
		Expect(shown(scene)).To(BeEmpty())
	})

	It("keeps a cleared handout apart from an untouched one when saved", func() {
		for _, pick := range []*string{nil, new("")} {
			state := &scenes.State{SceneID: "hall", Handout: pick}
			data, err := json.Marshal(state)
			Expect(err).ToNot(HaveOccurred())
			var loaded scenes.State
			Expect(json.Unmarshal(data, &loaded)).To(Succeed())
			Expect(loaded.Handout).To(Equal(pick))
		}
	})

	It("puts only a visible entry on the board", func() {
		entries := []scenes.JournalEntry{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}

		Expect(scenes.NewInfoBoard(entries, "b").Handout.Title).To(Equal("B"))
		Expect(scenes.NewInfoBoard(entries, "hidden").Handout).To(BeNil())
		Expect(scenes.NewInfoBoard(entries, "").Entries).To(HaveLen(2))
	})
})
