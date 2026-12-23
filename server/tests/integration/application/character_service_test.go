package application_test

import (
	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("CharacterService", func() {
	It("stores the looks of a character's token, and removes them again", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		service := characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{})
		character := &models.Character{Name: "Robin", CampaignID: "campaign"}
		Expect(service.Create(ctx, character)).To(Succeed())

		looks := []scenes.Look{
			{Name: "normal", Asset: "shared:/druid.png"},
			{Name: "bear", Asset: "shared:/bear.png", Size: &vectors.Vector2D{X: 2, Y: 2}},
		}
		Expect(service.SetLooks(ctx, character.ID, looks)).To(Succeed())
		Expect(service.CharacterLooks(ctx, character.ID)).To(Equal(looks))

		stored, err := service.Get(ctx, character.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(stored.Name).To(Equal("Robin"), "only the looks are changed")

		Expect(service.SetLooks(ctx, character.ID, nil)).To(Succeed())
		Expect(service.CharacterLooks(ctx, character.ID)).To(BeEmpty())
	})
})
