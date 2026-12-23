package infrastructure_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
)

var _ = Describe("What a campaign tells others about", func() {
	var (
		camps         *campaigns.Service
		journal       *journals.Service
		campaign      *models.Campaign
		owner, player *models.User
		calls         []string
	)

	record := func(name string) func(context.Context, string) {
		return func(_ context.Context, campaignID string) { calls = append(calls, name+" "+campaignID) }
	}

	BeforeEach(func(ctx SpecContext) {
		db := util_test.CreateDatabase(ctx)
		userRepo := repositories.NewUserRepository(db)
		bus := appevents.NewEventBus()
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), bus.Campaigns)
		journal = journals.NewService(repositories.NewJournalRepository(db), userRepo, bus.Journals)
		owner, player = util_test.CreateUser(), util_test.CreateUser()
		Expect(userRepo.Create(ctx, owner)).To(Succeed())
		Expect(userRepo.Create(ctx, player)).To(Succeed())
		campaign = &models.Campaign{Name: "Fellowship"}
		Expect(camps.CreateWithUser(ctx, campaign, owner)).To(Succeed())

		calls = nil
		bus.Campaigns.AfterMembersChange.Register(record("members"))
		bus.Journals.AfterChange.Register(record("entries"))
		bus.Journals.AfterNotesChange.Register(record("notes"))
		bus.Campaigns.AfterUpdate.Register(record("updated"))
		bus.Campaigns.AfterDelete.Register(record("deleted"))
	})

	It("tells when a member is added or removed", func(ctx SpecContext) {
		Expect(camps.AddUsers(ctx, campaign, player)).To(Succeed())
		Expect(calls).To(Equal([]string{"members " + campaign.ID}))

		Expect(camps.RemoveUser(ctx, campaign, player)).To(Succeed())
		Expect(calls).To(Equal([]string{"members " + campaign.ID, "members " + campaign.ID}))
	})

	It("tells when it is changed or deleted", func(ctx SpecContext) {
		campaign.Name = "Company"
		Expect(camps.Update(ctx, campaign)).To(Succeed())
		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())

		Expect(calls).To(Equal([]string{"updated " + campaign.ID, "deleted " + campaign.ID}))
	})

	It("says nothing when the owner can't be removed", func(ctx SpecContext) {
		Expect(camps.RemoveUser(ctx, campaign, owner)).To(MatchError(campaigns.ErrCannotRemoveOwner))

		Expect(calls).To(BeEmpty())
	})

	It("tells about notes apart from entries, which the info boards show", func(ctx SpecContext) {
		entry := &models.JournalEntry{CampaignID: campaign.ID, Title: "Quest"}
		Expect(journal.CreateEntry(ctx, entry)).To(Succeed())
		Expect(calls).To(Equal([]string{"entries " + campaign.ID}))

		calls = nil
		note := &models.JournalNote{AuthorID: player.ID, Text: "note"}
		Expect(journal.CreateNote(ctx, entry, note)).To(Succeed())
		note.Shared = true
		Expect(journal.UpdateNote(ctx, entry, note)).To(Succeed())
		Expect(journal.DeleteNote(ctx, entry, note.ID)).To(Succeed())
		Expect(calls).To(Equal([]string{"notes " + campaign.ID, "notes " + campaign.ID, "notes " + campaign.ID}))

		calls = nil
		Expect(journal.DeleteNote(ctx, entry, note.ID)).ToNot(Succeed())
		Expect(calls).To(BeEmpty())
	})
})
