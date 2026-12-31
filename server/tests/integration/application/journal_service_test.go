package application_test

import (
	"time"

	appevents "github.com/DaanV2/mechanus/server/application/events"
	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Journal Service", func() {
	var (
		service *journals.Service
		camps   *campaigns.Service
	)

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateIntegrationDatabase(setupCtx)
		service = journals.NewService(repositories.NewJournalRepository(db), repositories.NewUserRepository(db), &appevents.JournalEvents{})
		camps = campaigns.NewService(repositories.NewCampaignRepository(db), &appevents.CampaignEvents{})
	})

	// The time is given, as two entries made right after each other can get the same one
	create := func(ctx SpecContext, title string, age time.Duration) *models.JournalEntry {
		entry := &models.JournalEntry{CampaignID: "campaign", Title: title, Text: "text", Image: "shared:/a.png", Hidden: true}
		entry.CreatedAt = time.Now().Add(-age)
		Expect(service.CreateEntry(ctx, entry)).To(Succeed())

		return entry
	}

	It("reads what an info board may show of a campaign", func(ctx SpecContext) {
		campaign, other := &models.Campaign{Name: "Fellowship"}, &models.Campaign{Name: "Other"}
		Expect(camps.Create(ctx, campaign)).To(Succeed())
		Expect(camps.Create(ctx, other)).To(Succeed())
		add := func(campaignID, title string, age time.Duration, hidden bool) *models.JournalEntry {
			entry := &models.JournalEntry{CampaignID: campaignID, Title: title, Hidden: hidden}
			entry.CreatedAt = time.Now().Add(-age)
			Expect(service.CreateEntry(ctx, entry)).To(Succeed())

			return entry
		}
		add(campaign.ID, "Second", time.Minute, false)
		add(campaign.ID, "First", time.Hour, false)
		add(campaign.ID, "Secret", 0, true)
		add(other.ID, "Elsewhere", 0, false)
		Expect(service.DeleteEntry(ctx, add(campaign.ID, "Gone", 0, false))).To(Succeed())

		entries, err := service.VisibleEntries(ctx, campaign.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(HaveExactElements(HaveField("Title", "First"), HaveField("Title", "Second")))

		Expect(camps.Delete(ctx, campaign.ID)).To(Succeed())
		Expect(service.VisibleEntries(ctx, campaign.ID)).To(BeEmpty())
	})

	It("stores emptied fields and unhiding", func(ctx SpecContext) {
		entry := create(ctx, "Quest", 0)
		entry.Text, entry.Image = "", ""
		Expect(service.UpdateEntry(ctx, entry)).To(Succeed())
		Expect(service.SetEntryHidden(ctx, entry, false)).To(Succeed())

		stored, err := service.Entry(ctx, entry.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(stored.Text).To(BeEmpty())
		Expect(stored.Image).To(BeEmpty())
		Expect(stored.Hidden).To(BeFalse())

		note := &models.JournalNote{AuthorID: "author", Text: "note", Shared: true}
		Expect(service.CreateNote(ctx, entry, note)).To(Succeed())
		note.Shared = false
		Expect(service.UpdateNote(ctx, entry, note)).To(Succeed())
		storedNote, err := service.Note(ctx, note.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(storedNote.Shared).To(BeFalse())
	})

	It("lists a campaign's entries oldest first, and deletes an entry with its notes", func(ctx SpecContext) {
		second, first := create(ctx, "Second", time.Minute), create(ctx, "First", time.Hour)
		note := &models.JournalNote{AuthorID: "author", Text: "note"}
		Expect(service.CreateNote(ctx, first, note)).To(Succeed())

		journal, err := service.Get(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(journal.Entries).To(HaveLen(2))
		Expect(journal.Entries[0].ID).To(Equal(first.ID))
		Expect(journal.Notes[first.ID]).To(HaveLen(1))

		Expect(service.DeleteEntry(ctx, first)).To(Succeed())
		journal, err = service.Get(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(journal.Entries).To(HaveLen(1))
		Expect(journal.Entries[0].ID).To(Equal(second.ID))
		_, err = service.Note(ctx, note.ID)
		Expect(persistence.IsNotExist(err)).To(BeTrue())
		Expect(persistence.IsNotExist(service.DeleteEntry(ctx, first))).To(BeTrue())
	})

	It("stores nothing that breaks the limits of texts", func(ctx SpecContext) {
		entry := &models.JournalEntry{CampaignID: "campaign", Title: " "}
		Expect(service.CreateEntry(ctx, entry)).To(MatchError(journals.ErrInvalidTitle))
		Expect(service.CreateNote(ctx, entry, &models.JournalNote{Text: " "})).To(MatchError(journals.ErrInvalidNote))

		journal, err := service.Get(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(journal.Entries).To(BeEmpty())
	})
})
