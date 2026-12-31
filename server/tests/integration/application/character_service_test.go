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
		service := characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil)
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

	It("lists the characters of a player, with membersOnly only of the campaigns they are in", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		service := characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, nil)
		users := repositories.NewUserRepository(db)
		campaigns := repositories.NewCampaignRepository(db)

		player := util_test.CreateUser()
		Expect(users.Create(ctx, player)).To(Succeed())
		joined, left, deleted := &models.Campaign{Name: "joined"}, &models.Campaign{Name: "left"}, &models.Campaign{Name: "deleted"}
		for _, campaign := range []*models.Campaign{joined, left, deleted} {
			Expect(campaigns.Create(ctx, campaign)).To(Succeed())
			Expect(campaigns.LinkUser(ctx, campaign, player)).To(Succeed())
			Expect(service.Create(ctx, &models.Character{Name: campaign.Name, CampaignID: campaign.ID, OwnerID: player.ID})).To(Succeed())
		}
		Expect(service.Create(ctx, &models.Character{Name: "someone else", CampaignID: joined.ID, OwnerID: "other"})).To(Succeed())
		Expect(campaigns.UnlinkUser(ctx, left, player)).To(Succeed())
		Expect(campaigns.Delete(ctx, deleted.ID)).To(Succeed())

		names := func(campaignID string, membersOnly bool) []string {
			found, err := service.ListOwn(ctx, player.ID, campaignID, membersOnly)
			Expect(err).ToNot(HaveOccurred())
			result := make([]string, 0, len(found))
			for _, character := range found {
				result = append(result, character.Name)
			}

			return result
		}
		Expect(names("", true)).To(Equal([]string{"joined"}))
		Expect(names("", false)).To(Equal([]string{"joined", "left"}))
		Expect(names(left.ID, true)).To(BeEmpty())
	})
})
