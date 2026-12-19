package infrastructure_test

import (
	"context"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("CharacterServiceHandler", func() {
	var (
		handler                                *grpc.CharacterServiceHandler
		campaigns                              *application.CampaignService
		alice, bob, gm, outsider               *models.User
		campaign                               *models.Campaign
		asAlice, asBob, asGM, asSomeoneOutside func(context.Context) context.Context
	)

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		campaigns = application.NewCampaignService(repositories.NewCampaignRepository(db))
		handler = grpc.NewCharacterServiceHandler(
			application.NewCharacterService(repositories.NewCharacterRepository(db)),
			grpc.NewCampaignServiceHandler(campaigns, application.NewUserService(userRepo)),
		)

		alice, bob, gm, outsider = util_test.CreateUser(), util_test.CreateUser(), util_test.CreateGM(), util_test.CreateUser()
		for _, u := range []*models.User{alice, bob, gm, outsider} {
			Expect(userRepo.Create(ctx, u)).To(Succeed())
		}
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(campaigns.CreateWithUser(ctx, campaign, alice)).To(Succeed())
		Expect(campaigns.AddUsers(ctx, campaign, bob)).To(Succeed())

		asAlice, asBob, asGM, asSomeoneOutside = withUser(alice), withUser(bob), withUser(gm), withUser(outsider)
	})

	create := func(ctx context.Context, name, ownerID string) (*campaignsv1.Character, error) {
		resp, err := handler.Create(ctx, connect.NewRequest(&campaignsv1.CreateCharacterRequest{CampaignId: campaign.ID, Name: name, OwnerId: ownerID}))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetCharacter(), nil
	}
	list := func(ctx context.Context, campaignID string) ([]*campaignsv1.Character, error) {
		resp, err := handler.List(ctx, connect.NewRequest(&campaignsv1.ListCharactersRequest{CampaignId: campaignID}))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetCharacters(), nil
	}
	rename := func(ctx context.Context, id string) error {
		_, err := handler.Rename(ctx, connect.NewRequest(&campaignsv1.RenameCharacterRequest{Id: id, Name: "Strider"}))

		return err
	}
	remove := func(ctx context.Context, id string) error {
		_, err := handler.Delete(ctx, connect.NewRequest(&campaignsv1.DeleteCharacterRequest{Id: id}))

		return err
	}

	It("lists a member's character with the member as its player", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(character.GetOwnerId()).To(Equal(alice.ID))

		listed, err := list(asBob(ctx), campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(listed).To(HaveLen(1))
		Expect(listed[0].GetCanManage()).To(BeFalse(), "bob doesn't play it")
	})

	It("lets a gm create a character for a member, and manage it", func(ctx SpecContext) {
		character, err := create(asGM(ctx), "Sam", bob.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(character.GetOwnerId()).To(Equal(bob.ID))
		Expect(rename(asGM(ctx), character.GetId())).To(Succeed())
		Expect(remove(asGM(ctx), character.GetId())).To(Succeed())
	})

	It("keeps players to their own characters", func(ctx SpecContext) {
		_, err := create(asBob(ctx), "Sam", alice.ID)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))

		character, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())
		Expect(connect.CodeOf(rename(asBob(ctx), character.GetId()))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(remove(asBob(ctx), character.GetId()))).To(Equal(connect.CodePermissionDenied))
		Expect(rename(asAlice(ctx), character.GetId())).To(Succeed())
		Expect(remove(asAlice(ctx), character.GetId())).To(Succeed())
	})

	It("hides the campaign and its characters from outsiders", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())

		_, err = list(asSomeoneOutside(ctx), campaign.ID)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
		Expect(connect.CodeOf(rename(asSomeoneOutside(ctx), character.GetId()))).To(Equal(connect.CodeNotFound))
	})

	It("lists every character only for a gm", func(ctx SpecContext) {
		_, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(list(asGM(ctx), "")).To(HaveLen(1))
		_, err = list(asAlice(ctx), "")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))

		Expect(campaigns.Delete(ctx, campaign.ID)).To(Succeed())
		Expect(list(asGM(ctx), "")).To(BeEmpty(), "characters of deleted campaigns are left out")
	})

	It("needs a player of the campaign and a name", func(ctx SpecContext) {
		_, err := create(asGM(ctx), "Nobody", outsider.ID)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
		_, err = create(asAlice(ctx), " ", "")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
	})
})
