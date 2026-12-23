package infrastructure_test

import (
	"os"

	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the example config folder", func() {
	const dir = "../../../../docs/examples/battlemap"

	DescribeTable("has tokens with art for the entities of its scenes",
		func(ctx SpecContext, sceneID string, entities ...string) {
			store := scenestore.NewConfigStore(dir, scenestore.RoomID)
			_, err := store.ListSceneConfigs(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(store.Errors()).To(BeEmpty())

			cfg, err := store.GetSceneConfig(ctx, sceneID)
			Expect(err).ToNot(HaveOccurred())
			files := assets.NewStore(os.DirFS(dir))
			drawn := []string{}
			for _, e := range cfg.Entities {
				if e.Token == "" {
					continue
				}
				art := cfg.TokenArt(e.Token)
				Expect(art).ToNot(BeNil(), e.ID)
				_, err := files.Resolve(art.Location, art.Asset)
				Expect(err).ToNot(HaveOccurred(), e.ID)
				drawn = append(drawn, e.ID)
			}
			Expect(drawn).To(ConsistOf(entities))
		},
		Entry("the tavern", "example-tavern", "barkeep", "spy"),
		Entry("the scene of the pack", "goblin-caves:goblin-lair", "boss"),
	)
})
