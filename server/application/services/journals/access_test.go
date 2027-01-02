package journals_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/campaigns"
	"github.com/DaanV2/mechanus/server/application/services/journals"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
)

var _ = Describe("who may do what with a note", func() {
	DescribeTable("depends on its author and whether it is shared",
		func(caller campaigns.Caller, shared, see, edit, remove bool) {
			note := &models.JournalNote{AuthorID: "frodo", Shared: shared}

			Expect(journals.VisibleNotes(caller, []*models.JournalNote{note})).To(HaveLen(map[bool]int{true: 1}[see]))
			Expect(journals.CanEditNote(caller, note)).To(Equal(edit))
			Expect(journals.CanDeleteNote(caller, note)).To(Equal(remove))
		},
		Entry("the author, private", campaigns.Caller{UserID: "frodo"}, false, true, true, true),
		Entry("a GM, private", campaigns.Caller{UserID: "gandalf", GM: true}, false, true, false, true),
		Entry("a player, private", campaigns.Caller{UserID: "sam"}, false, false, false, false),
		Entry("a player, shared", campaigns.Caller{UserID: "sam"}, true, true, false, false),
	)
})
