package infrastructure_test

import (
	appscenes "github.com/DaanV2/mechanus/server/application/services/scenes"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/scenestore"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	_ appscenes.SceneStateStore = (*scenestore.StateStore)(nil)
	_ appscenes.SessionStore    = (*scenestore.StateStore)(nil)
)

var _ = Describe("scenestore StateStore", func() {
	It("round trips scene state through the database", func(ctx SpecContext) {
		store, err := scenestore.NewDBStateStore(util_test.CreateIntegrationDatabase(ctx))
		Expect(err).ToNot(HaveOccurred())

		_, err = store.LoadSceneState(ctx, "a", "cave")
		Expect(err).To(MatchError(scenes.ErrStateNotFound))

		state := &scenes.State{
			SceneID:   "cave",
			VariantID: "collapse",
			Entities:  map[string]scenes.EntityState{"troll": {Hidden: false, Removed: true}},
			Spawned:   []scenes.Entity{{ID: "bat", Kind: scenes.EntityEnemy, Name: "Bat"}},
			Overrides: scenes.Instructions{Lights: map[string]scenes.LightInstruction{"ambient": {On: false}}},
			Fog: &scenes.Fog{Enabled: true, Shapes: []scenes.FogShape{
				{Reveal: true, Points: []vectors.Vector2D{{}, {X: 4}, {Y: 4}}},
			}},
		}
		Expect(store.SaveSceneState(ctx, "a", state)).To(Succeed())

		loaded, err := store.LoadSceneState(ctx, "a", "cave")
		Expect(err).ToNot(HaveOccurred())
		Expect(loaded).To(Equal(state))

		_, err = store.LoadSceneState(ctx, "b", "cave")
		Expect(err).To(MatchError(scenes.ErrStateNotFound), "another campaign has not played the scene")
	})

	It("removes what every campaign saved of a deleted scene", func(ctx SpecContext) {
		store, err := scenestore.NewDBStateStore(util_test.CreateIntegrationDatabase(ctx))
		Expect(err).ToNot(HaveOccurred())
		for _, campaign := range []string{"a", "b"} {
			Expect(store.SaveSceneState(ctx, campaign, &scenes.State{SceneID: "cave"})).To(Succeed())
		}
		Expect(store.SaveSceneState(ctx, "a", &scenes.State{SceneID: "pack:cave"})).To(Succeed())
		Expect(store.SaveSession(ctx, scenes.Session{CampaignID: "a", SceneID: "cave"})).To(Succeed())
		Expect(store.SaveSession(ctx, scenes.Session{CampaignID: "b", SceneID: "road"})).To(Succeed())

		Expect(store.DeleteScene(ctx, "cave")).To(Succeed())

		for _, campaign := range []string{"a", "b"} {
			_, err = store.LoadSceneState(ctx, campaign, "cave")
			Expect(err).To(MatchError(scenes.ErrStateNotFound))
		}
		Expect(store.LoadSceneState(ctx, "a", "pack:cave")).ToNot(BeNil())
		Expect(store.LoadSession(ctx, "a")).To(Equal(scenes.Session{CampaignID: "a"}))
		Expect(store.LoadSession(ctx, "b")).To(Equal(scenes.Session{CampaignID: "b", SceneID: "road"}))
	})

	It("stores the current campaign and the session of each campaign", func(ctx SpecContext) {
		store, err := scenestore.NewDBStateStore(util_test.CreateIntegrationDatabase(ctx))
		Expect(err).ToNot(HaveOccurred())

		Expect(store.CurrentCampaign(ctx)).To(BeEmpty())
		Expect(store.LoadSession(ctx, "a")).To(Equal(scenes.Session{CampaignID: "a"}))

		Expect(store.SetCurrentCampaign(ctx, "a")).To(Succeed())
		Expect(store.SetCurrentCampaign(ctx, "b")).To(Succeed())
		Expect(store.SaveSession(ctx, scenes.Session{CampaignID: "a", SceneID: "road"})).To(Succeed())
		Expect(store.SaveSession(ctx, scenes.Session{CampaignID: "a", SceneID: "cave"})).To(Succeed())

		Expect(store.CurrentCampaign(ctx)).To(Equal("b"))
		Expect(store.LoadSession(ctx, "a")).To(Equal(scenes.Session{CampaignID: "a", SceneID: "cave"}))
	})
})
