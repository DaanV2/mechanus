package application_test

import (
	"time"

	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/repositories"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Journal Service", func() {
	var service *application.JournalService

	BeforeEach(func(setupCtx SpecContext) {
		db := util_test.CreateIntegrationDatabase(setupCtx)
		service = application.NewJournalService(repositories.NewJournalRepository(db))
	})

	// The time is given, as two entries made right after each other can get the same one
	create := func(ctx SpecContext, title string, age time.Duration) *models.JournalEntry {
		entry := &models.JournalEntry{CampaignID: "campaign", Title: title, Text: "text", Image: "shared:/a.png", Hidden: true}
		entry.CreatedAt = time.Now().Add(-age)
		Expect(service.CreateEntry(ctx, entry)).To(Succeed())

		return entry
	}

	It("stores emptied fields and unhiding", func(ctx SpecContext) {
		entry := create(ctx, "Quest", 0)
		entry.Text, entry.Image = "", ""
		Expect(service.UpdateEntry(ctx, entry)).To(Succeed())
		Expect(service.SetEntryHidden(ctx, entry.ID, false)).To(Succeed())

		stored, err := service.Entry(ctx, entry.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(stored.Text).To(BeEmpty())
		Expect(stored.Image).To(BeEmpty())
		Expect(stored.Hidden).To(BeFalse())

		note := &models.JournalNote{EntryID: entry.ID, AuthorID: "author", Text: "note", Shared: true}
		Expect(service.CreateNote(ctx, note)).To(Succeed())
		note.Shared = false
		Expect(service.UpdateNote(ctx, note)).To(Succeed())
		storedNote, err := service.Note(ctx, note.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(storedNote.Shared).To(BeFalse())
	})

	It("lists a campaign's entries oldest first, and deletes an entry with its notes", func(ctx SpecContext) {
		second, first := create(ctx, "Second", time.Minute), create(ctx, "First", time.Hour)
		note := &models.JournalNote{EntryID: first.ID, AuthorID: "author", Text: "note"}
		Expect(service.CreateNote(ctx, note)).To(Succeed())

		journal, err := service.Get(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(journal.Entries).To(HaveLen(2))
		Expect(journal.Entries[0].ID).To(Equal(first.ID))
		Expect(journal.Notes[first.ID]).To(HaveLen(1))

		Expect(service.DeleteEntry(ctx, first.ID)).To(Succeed())
		journal, err = service.Get(ctx, "campaign")
		Expect(err).ToNot(HaveOccurred())
		Expect(journal.Entries).To(HaveLen(1))
		Expect(journal.Entries[0].ID).To(Equal(second.ID))
		_, err = service.Note(ctx, note.ID)
		Expect(persistence.IsNotExist(err)).To(BeTrue())
		Expect(persistence.IsNotExist(service.DeleteEntry(ctx, first.ID))).To(BeTrue())
	})
})
