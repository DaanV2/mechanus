package infrastructure_test

import (
	"context"
	"strings"
	"testing/fstest"

	"connectrpc.com/connect"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/application/services/users"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	"github.com/DaanV2/mechanus/server/infrastructure/transport/grpc"
	campaignsv1 "github.com/DaanV2/mechanus/server/proto/campaigns/v1"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("JournalServiceHandler", func() {
	const image = "shared:/map.png"

	var (
		handler                             *grpc.JournalServiceHandler
		files                               fstest.MapFS
		campaign                            *models.Campaign
		asOwner, asPlayer, asGM, asOutsider func(context.Context) context.Context
		owner, player                       *models.User
	)

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		campaigns := campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{})
		files = fstest.MapFS{
			"shared/map.png":   {Data: []byte("image")},
			"shared/video.mp4": {Data: []byte("video")},
		}
		journalService := journals.NewService(repositories.NewJournalRepository(db), repositories.NewUserRepository(db), &appevents.JournalEvents{})
		handler = grpc.NewJournalServiceHandler(
			journalService,
			journals.NewAccess(journalService, campaigns),
			grpc.NewCampaignServiceHandler(campaigns, users.NewService(userRepo, nil)),
			assets.NewStore(files),
		)

		// The owner of the campaign is an ordinary user, the gm isn't a member
		owner, player = util_test.CreateUser(), util_test.CreateUser()
		gm, outsider := util_test.CreateGM(), util_test.CreateUser()
		for _, u := range []*models.User{owner, player, gm, outsider} {
			Expect(userRepo.Create(ctx, u)).To(Succeed())
		}
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(campaigns.CreateWithUser(ctx, campaign, owner)).To(Succeed())
		Expect(campaigns.AddUsers(ctx, campaign, player)).To(Succeed())

		asOwner, asPlayer, asGM, asOutsider = withUser(owner), withUser(player), withUser(gm), withUser(outsider)
	})

	create := func(ctx context.Context, req *campaignsv1.CreateJournalEntryRequest) (*campaignsv1.JournalEntry, error) {
		req.CampaignId = campaign.ID
		resp, err := handler.CreateEntry(ctx, connect.NewRequest(req))
		if err != nil {
			return nil, err
		}

		return resp.Msg.GetEntry(), nil
	}
	entry := func(ctx context.Context, title string, hidden bool) *campaignsv1.JournalEntry {
		e, err := create(asGM(ctx), &campaignsv1.CreateJournalEntryRequest{Title: title, Text: "text", Hidden: hidden})
		Expect(err).ToNot(HaveOccurred())

		return e
	}
	list := func(ctx context.Context) []*campaignsv1.JournalEntry {
		resp, err := handler.List(ctx, connect.NewRequest(&campaignsv1.ListJournalRequest{CampaignId: campaign.ID}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg.GetEntries()
	}
	setHidden := func(ctx context.Context, id string, hidden bool) error {
		_, err := handler.SetEntryHidden(ctx, connect.NewRequest(&campaignsv1.SetJournalEntryHiddenRequest{Id: id, Hidden: hidden}))

		return err
	}
	note := func(ctx context.Context, entryID string, shared bool) *campaignsv1.JournalNote {
		resp, err := handler.CreateNote(ctx, connect.NewRequest(&campaignsv1.CreateJournalNoteRequest{EntryId: entryID, Text: "note", Shared: shared}))
		Expect(err).ToNot(HaveOccurred())

		return resp.Msg.GetNote()
	}
	updateNote := func(ctx context.Context, id string) error {
		_, err := handler.UpdateNote(ctx, connect.NewRequest(&campaignsv1.UpdateJournalNoteRequest{Id: id, Text: "changed", Shared: true}))

		return err
	}
	deleteNote := func(ctx context.Context, id string) error {
		_, err := handler.DeleteNote(ctx, connect.NewRequest(&campaignsv1.DeleteJournalNoteRequest{Id: id}))

		return err
	}

	It("shows hidden entries to GMs only, not even to the campaign owner", func(ctx SpecContext) {
		entry(ctx, "Visible", false)
		entry(ctx, "Secret", true)

		Expect(list(asGM(ctx))).To(HaveLen(2))
		for _, as := range []func(context.Context) context.Context{asOwner, asPlayer} {
			entries := list(as(ctx))
			Expect(entries).To(HaveLen(1))
			Expect(entries[0].GetTitle()).To(Equal("Visible"))
		}
	})

	It("lets only GMs manage entries", func(ctx SpecContext) {
		e := entry(ctx, "Quest", false)

		_, err := create(asOwner(ctx), &campaignsv1.CreateJournalEntryRequest{Title: "Mine"})
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		_, err = handler.UpdateEntry(asOwner(ctx), connect.NewRequest(&campaignsv1.UpdateJournalEntryRequest{Id: e.GetId(), Title: "Mine"}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(setHidden(asOwner(ctx), e.GetId(), true))).To(Equal(connect.CodePermissionDenied))
		_, err = handler.DeleteEntry(asOwner(ctx), connect.NewRequest(&campaignsv1.DeleteJournalEntryRequest{Id: e.GetId()}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodePermissionDenied))
	})

	It("keeps the journal from outsiders", func(ctx SpecContext) {
		e := entry(ctx, "Quest", false)
		n := note(asPlayer(ctx), e.GetId(), true)

		_, err := handler.List(asOutsider(ctx), connect.NewRequest(&campaignsv1.ListJournalRequest{CampaignId: campaign.ID}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
		_, err = handler.CreateNote(asOutsider(ctx), connect.NewRequest(&campaignsv1.CreateJournalNoteRequest{EntryId: e.GetId(), Text: "hi"}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeNotFound))
		Expect(connect.CodeOf(deleteNote(asOutsider(ctx), n.GetId()))).To(Equal(connect.CodeNotFound))
	})

	It("refuses an invalid text before looking for what it belongs to", func(ctx SpecContext) {
		_, err := handler.CreateNote(asOutsider(ctx), connect.NewRequest(&campaignsv1.CreateJournalNoteRequest{EntryId: "unknown", Text: " "}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
	})

	It("shows a private note to its author and GMs only", func(ctx SpecContext) {
		e := entry(ctx, "Quest", false)
		n := note(asPlayer(ctx), e.GetId(), false)

		Expect(list(asPlayer(ctx))[0].GetNotes()).To(HaveLen(1))
		Expect(list(asGM(ctx))[0].GetNotes()).To(HaveLen(1))
		Expect(list(asOwner(ctx))[0].GetNotes()).To(BeEmpty())
		Expect(connect.CodeOf(updateNote(asOwner(ctx), n.GetId()))).To(Equal(connect.CodeNotFound))
		Expect(connect.CodeOf(deleteNote(asOwner(ctx), n.GetId()))).To(Equal(connect.CodeNotFound))
	})

	It("lets only the author change a shared note, and GMs delete it", func(ctx SpecContext) {
		e := entry(ctx, "Quest", false)
		n := note(asPlayer(ctx), e.GetId(), true)

		seen := list(asOwner(ctx))[0].GetNotes()
		Expect(seen).To(HaveLen(1))
		Expect(seen[0].GetAuthorName()).To(Equal(player.Username))
		Expect(seen[0].GetCanEdit()).To(BeFalse())
		Expect(seen[0].GetCanDelete()).To(BeFalse())
		Expect(connect.CodeOf(updateNote(asOwner(ctx), n.GetId()))).To(Equal(connect.CodePermissionDenied))
		Expect(connect.CodeOf(updateNote(asGM(ctx), n.GetId()))).To(Equal(connect.CodePermissionDenied))
		Expect(updateNote(asPlayer(ctx), n.GetId())).To(Succeed())
		Expect(deleteNote(asGM(ctx), n.GetId())).To(Succeed())
		Expect(list(asPlayer(ctx))[0].GetNotes()).To(BeEmpty())
	})

	It("takes notes away with a hidden entry, and brings them back", func(ctx SpecContext) {
		e := entry(ctx, "Quest", false)
		n := note(asPlayer(ctx), e.GetId(), false)
		Expect(setHidden(asGM(ctx), e.GetId(), true)).To(Succeed())

		Expect(list(asPlayer(ctx))).To(BeEmpty())
		Expect(connect.CodeOf(updateNote(asPlayer(ctx), n.GetId()))).To(Equal(connect.CodeNotFound))
		Expect(connect.CodeOf(deleteNote(asPlayer(ctx), n.GetId()))).To(Equal(connect.CodeNotFound))

		Expect(setHidden(asGM(ctx), e.GetId(), false)).To(Succeed())
		Expect(list(asPlayer(ctx))[0].GetNotes()).To(HaveLen(1))
	})

	It("accepts only existing shared images", func(ctx SpecContext) {
		for _, ref := range []string{"https://example.com/a.png", "shared:/missing.png", "shared:/video.mp4", "maps/map.png"} {
			_, err := create(asGM(ctx), &campaignsv1.CreateJournalEntryRequest{Title: "Handout", Image: ref})
			Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument), ref)
		}

		e, err := create(asGM(ctx), &campaignsv1.CreateJournalEntryRequest{Title: "Handout", Image: image})
		Expect(err).ToNot(HaveOccurred())
		Expect(e.GetImageUrl()).To(HavePrefix("/assets/shared/map.png?"))
	})

	It("keeps an entry whose image was removed editable", func(ctx SpecContext) {
		e, err := create(asGM(ctx), &campaignsv1.CreateJournalEntryRequest{Title: "Handout", Image: image})
		Expect(err).ToNot(HaveOccurred())
		delete(files, "shared/map.png")

		Expect(list(asPlayer(ctx))[0].GetImageUrl()).To(BeEmpty())
		_, err = handler.UpdateEntry(asGM(ctx), connect.NewRequest(&campaignsv1.UpdateJournalEntryRequest{Id: e.GetId(), Title: "Renamed", Image: image}))
		Expect(err).ToNot(HaveOccurred())
	})

	It("refuses an empty or too long title and note", func(ctx SpecContext) {
		for _, title := range []string{" ", strings.Repeat("a", 201)} {
			_, err := create(asGM(ctx), &campaignsv1.CreateJournalEntryRequest{Title: title})
			Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
		}
		e := entry(ctx, "Quest", false)
		_, err := handler.CreateNote(asPlayer(ctx), connect.NewRequest(&campaignsv1.CreateJournalNoteRequest{EntryId: e.GetId(), Text: "  "}))
		Expect(connect.CodeOf(err)).To(Equal(connect.CodeInvalidArgument))
	})
})
