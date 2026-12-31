package infrastructure_test

import (
	"context"
	"math"
	"os"
	"slices"
	"strings"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/characters"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/engine/authentication/roles"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("CharacterServiceHandler", func() {
	var (
		access                                 *characters.Access
		images                                 *assets.Manager
		handler                                *grpc.CharacterServiceHandler
		camps                                  *campaigns.Service
		alice, bob, gm, outsider               *models.User
		campaign                               *models.Campaign
		asAlice, asBob, asGM, asSomeoneOutside func(context.Context) context.Context
	)

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{})
		dir := GinkgoT().TempDir()
		for _, file := range []string{"shared/druid.png", "shared/bear.png", "packs/caves/shared/bat.png", "shared/note.txt", "scenes/cave/secret.png"} {
			util_test.WriteRawFile(dir, file, "content")
		}
		store := assets.NewStore(os.DirFS(dir))
		images = assets.NewManager(dir, store, nil, 1024)
		characterService := characters.NewService(repositories.NewCharacterRepository(db), &appevents.CharacterEvents{}, store)
		access = characters.NewAccess(characterService, camps)
		handler = grpc.NewCharacterServiceHandler(
			characterService,
			access,
			grpc.NewCampaignServiceHandler(camps, users.NewService(userRepo, nil)),
			images,
		)

		alice, bob, gm, outsider = util_test.CreateUser(), util_test.CreateUser(), util_test.CreateGM(), util_test.CreateUser()
		for _, u := range []*models.User{alice, bob, gm, outsider} {
			Expect(userRepo.Create(ctx, u)).To(Succeed())
		}
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(camps.CreateWithUser(ctx, campaign, alice)).To(Succeed())
		Expect(camps.AddUsers(ctx, campaign, bob)).To(Succeed())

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

		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())
		Expect(list(asGM(ctx), "")).To(BeEmpty(), "characters of deleted campaigns are left out")
	})

	listOwn := func(ctx context.Context, campaignID string) ([]string, error) {
		resp, err := handler.List(ctx, connect.NewRequest(&campaignsv1.ListCharactersRequest{CampaignId: campaignID, Own: true}))
		if err != nil {
			return nil, err
		}

		names := []string{}
		for _, character := range resp.Msg.GetCharacters() {
			names = append(names, character.GetName())
		}

		return names, nil
	}
	get := func(ctx context.Context, id string) (*campaignsv1.Character, error) {
		resp, err := handler.Get(ctx, connect.NewRequest(&campaignsv1.GetCharacterRequest{Id: id}))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetCharacter(), nil
	}

	It("lets the members and gms of a campaign read a character", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())

		read, err := get(asBob(ctx), character.GetId())
		Expect(err).ToNot(HaveOccurred())
		Expect(read.GetName()).To(Equal("Frodo"))
		Expect(read.GetCanManage()).To(BeFalse(), "bob doesn't play it")

		read, err = get(asAlice(ctx), character.GetId())
		Expect(err).ToNot(HaveOccurred())
		Expect(read.GetCanManage()).To(BeTrue())

		read, err = get(asGM(ctx), character.GetId())
		Expect(err).ToNot(HaveOccurred())
		Expect(read.GetCanManage()).To(BeTrue())

		_, err = get(asSomeoneOutside(ctx), character.GetId())
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
		_, err = get(asGM(ctx), "unknown")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))

		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())
		_, err = get(asGM(ctx), character.GetId())
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound), "its campaign is deleted")
	})

	It("lists only the caller's own characters, over every campaign", func(ctx SpecContext) {
		other := &models.Campaign{Name: "Council"}
		Expect(camps.CreateWithUser(ctx, other, bob)).To(Succeed())
		_, err := create(asAlice(ctx), "Frodo", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = create(asBob(ctx), "Sam", "")
		Expect(err).ToNot(HaveOccurred())
		_, err = handler.Create(asBob(ctx), connect.NewRequest(&campaignsv1.CreateCharacterRequest{CampaignId: other.ID, Name: "Boromir"}))
		Expect(err).ToNot(HaveOccurred())

		Expect(listOwn(asBob(ctx), "")).To(Equal([]string{"Boromir", "Sam"}))
		Expect(listOwn(asBob(ctx), campaign.ID)).To(Equal([]string{"Sam"}))
		Expect(listOwn(asGM(ctx), "")).To(BeEmpty(), "the gm plays none")
		Expect(listOwn(asGM(ctx), campaign.ID)).To(BeEmpty())
		_, err = listOwn(asSomeoneOutside(ctx), campaign.ID)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))

		Expect(camps.Delete(ctx, other.ID)).To(Succeed())
		Expect(listOwn(asBob(ctx), "")).To(Equal([]string{"Sam"}), "characters of deleted campaigns are left out")
	})

	It("leaves out the own characters of a campaign the player left, until they are added again", func(ctx SpecContext) {
		_, err := create(asBob(ctx), "Sam", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(camps.RemoveUser(ctx, campaign, bob)).To(Succeed())
		Expect(listOwn(asBob(ctx), "")).To(BeEmpty())

		Expect(camps.AddUsers(ctx, campaign, bob)).To(Succeed())
		Expect(listOwn(asBob(ctx), "")).To(Equal([]string{"Sam"}))
	})

	setToken := func(ctx context.Context, id string, looks ...*campaignsv1.TokenLook) (*campaignsv1.Character, error) {
		resp, err := handler.SetToken(ctx, connect.NewRequest(&campaignsv1.SetCharacterTokenRequest{Id: id, Looks: looks}))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetCharacter(), nil
	}
	druid := &campaignsv1.TokenLook{Name: "normal", Asset: "shared:/druid.png"}
	bear := &campaignsv1.TokenLook{Name: "bear", Asset: "shared:/bear.png", Width: 2, Height: 2}

	It("stores the token the player or a gm gives a character", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())

		_, err = setToken(asGM(ctx), character.GetId(), druid)
		Expect(err).ToNot(HaveOccurred())
		_, err = setToken(asAlice(ctx), character.GetId(), druid)
		Expect(err).ToNot(HaveOccurred(), "what the character has stays usable")
		_, err = setToken(asGM(ctx), character.GetId(), druid, bear)
		Expect(err).ToNot(HaveOccurred())

		listed, err := list(asBob(ctx), campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		looks := listed[0].GetLooks()
		Expect(looks).To(HaveLen(2))
		Expect(looks[0].GetWidth()).To(BeZero())
		Expect(looks[1].GetName()).To(Equal("bear"))
		Expect(looks[1].GetHeight()).To(Equal(2.0))

		_, err = setToken(asAlice(ctx), character.GetId())
		Expect(err).ToNot(HaveOccurred())
		listed, err = list(asBob(ctx), campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(listed[0].GetLooks()).To(BeEmpty(), "no looks removes the token")
	})

	It("refuses to change the token of another player's character", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())

		_, err = setToken(asBob(ctx), character.GetId(), druid)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		_, err = setToken(asSomeoneOutside(ctx), character.GetId(), druid)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
	})

	DescribeTable("refuses looks that can't be drawn",
		func(ctx SpecContext, looks []*campaignsv1.TokenLook) {
			character, err := create(asAlice(ctx), "Robin", "")
			Expect(err).ToNot(HaveOccurred())

			// As a gm, who may use any shared image: the looks themselves are what is wrong
			_, err = setToken(asGM(ctx), character.GetId(), looks...)
			Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
		},
		Entry("an image that doesn't exist", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/gone.png"}}),
		Entry("a file that isn't an image", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/note.txt"}}),
		Entry("a reference outside the shared folder", []*campaignsv1.TokenLook{{Name: "a", Asset: "https://example.com/a.png"}}),
		Entry("a path out of the shared folder", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/../scenes/cave/secret.png"}}),
		Entry("a size that is too large", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/druid.png", Width: 21, Height: 1}}),
		Entry("a size that is not a number", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/druid.png", Width: math.NaN(), Height: 1}}),
		Entry("two looks with one name", []*campaignsv1.TokenLook{druid, druid}),
		Entry("a size without height", []*campaignsv1.TokenLook{{Name: "a", Asset: "shared:/druid.png", Width: 1}}),
	)

	// upload stores an image the way the upload route does, after asking where it goes.
	upload := func(ctx context.Context, who *models.User, id, name string) (string, error) {
		caller := campaigns.Caller{UserID: who.ID, GM: slices.Contains(who.Roles, roles.GM.String())}
		p, err := access.NewImagePath(ctx, caller, id, name)
		if err != nil {
			return "", err
		}
		asset, err := images.Save(ctx, "", p, strings.NewReader("png"))
		if err != nil {
			return "", err
		}

		return asset.Reference, nil
	}
	listImages := func(ctx context.Context, id string) ([]*campaignsv1.CharacterImage, error) {
		resp, err := handler.ListImages(ctx, connect.NewRequest(&campaignsv1.ListCharacterImagesRequest{Id: id}))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetImages(), nil
	}
	deleteImage := func(ctx context.Context, id, name string) error {
		_, err := handler.DeleteImage(ctx, connect.NewRequest(&campaignsv1.DeleteCharacterImageRequest{Id: id, Name: name}))

		return err
	}

	It("keeps the images of characters apart, to use in their looks", func(ctx SpecContext) {
		mine, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())
		theirs, err := create(asBob(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())

		Expect(listImages(asAlice(ctx), mine.GetId())).To(BeEmpty(), "nothing was uploaded yet")
		ref, err := upload(ctx, alice, mine.GetId(), "token.png")
		Expect(err).ToNot(HaveOccurred())
		other, err := upload(ctx, bob, theirs.GetId(), "token.png")
		Expect(err).ToNot(HaveOccurred())
		Expect(ref).To(Equal("shared:/characters/" + alice.ID + "/" + mine.GetId() + "/token.png"))
		Expect(other).ToNot(Equal(ref))

		list, err := listImages(asAlice(ctx), mine.GetId())
		Expect(err).ToNot(HaveOccurred())
		Expect(list).To(HaveLen(1))
		Expect(list[0].GetName()).To(Equal("token.png"))
		Expect(list[0].GetAsset()).To(Equal(ref))

		Expect(deleteImage(asAlice(ctx), mine.GetId(), "token.png")).To(Succeed())
		Expect(listImages(asAlice(ctx), mine.GetId())).To(BeEmpty())
		Expect(listImages(asBob(ctx), theirs.GetId())).To(HaveLen(1))
	})

	It("refuses the images of another player's character", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())

		_, err = upload(ctx, bob, character.GetId(), "token.png")
		Expect(err).To(MatchError(characters.ErrNotOwner))
		_, err = listImages(asBob(ctx), character.GetId())
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(deleteImage(asBob(ctx), character.GetId(), "token.png"))).To(Equal(connect.CodePermissionDenied))
	})

	DescribeTable("refuses an image name that is a path or not an image",
		func(ctx SpecContext, name string) {
			character, err := create(asAlice(ctx), "Robin", "")
			Expect(err).ToNot(HaveOccurred())

			_, err = upload(ctx, alice, character.GetId(), name)
			Expect(err).To(MatchError(characters.ErrInvalidImageName))
			Expect(connect.CodeOf(deleteImage(asAlice(ctx), character.GetId(), name))).To(Equal(connect.CodeInvalidArgument))
		},
		Entry("a path", "../token.png"),
		Entry("a windows path", `..\token.png`),
		Entry("a video", "token.mp4"),
		Entry("no extension", "token"),
	)

	It("lets a player only use the character's own images, and a gm any", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())

		_, err = setToken(asAlice(ctx), character.GetId(), druid)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument), "a shared image of the GM")
		_, err = setToken(asGM(ctx), character.GetId(), druid)
		Expect(err).ToNot(HaveOccurred())

		// What the character has stays usable, next to a new one of its own
		_, err = upload(ctx, alice, character.GetId(), "bear.png")
		Expect(err).ToNot(HaveOccurred())
		own := &campaignsv1.TokenLook{Name: "mine", Asset: "shared:/characters/" + alice.ID + "/" + character.GetId() + "/bear.png"}
		_, err = setToken(asAlice(ctx), character.GetId(), druid, own)
		Expect(err).ToNot(HaveOccurred())
	})

	It("lets a gm use the image of a content pack, and not a player", func(ctx SpecContext) {
		character, err := create(asAlice(ctx), "Robin", "")
		Expect(err).ToNot(HaveOccurred())
		bat := &campaignsv1.TokenLook{Name: "bat", Asset: "caves:shared:/bat.png"}

		_, err = setToken(asAlice(ctx), character.GetId(), bat)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
		_, err = setToken(asGM(ctx), character.GetId(), bat)
		Expect(err).ToNot(HaveOccurred())
	})

	It("needs a player of the campaign and a name", func(ctx SpecContext) {
		_, err := create(asGM(ctx), "Nobody", outsider.ID)
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeFailedPrecondition))
		_, err = create(asAlice(ctx), " ", "")
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
	})
})
