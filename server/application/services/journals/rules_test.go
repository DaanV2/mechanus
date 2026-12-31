package journals_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/application/services/journals"
)

var _ = Describe("the limits of journal texts", func() {
	It("trims a title, and counts characters rather than bytes", func() {
		title := strings.Repeat("é", journals.MaxTitle)

		Expect(journals.EntryContent(" "+title+" ", "")).To(Equal(title))
	})

	DescribeTable("refuses an entry",
		func(title, text string, expected error) {
			_, err := journals.EntryContent(title, text)
			Expect(err).To(MatchError(expected))
		},
		Entry("without a title", "  ", "", journals.ErrInvalidTitle),
		Entry("with a long title", strings.Repeat("a", journals.MaxTitle+1), "", journals.ErrInvalidTitle),
		Entry("with a long text", "a", strings.Repeat("a", journals.MaxText+1), journals.ErrInvalidText),
	)

	It("refuses an empty or long note", func() {
		for _, text := range []string{" ", strings.Repeat("a", journals.MaxNote+1)} {
			_, err := journals.NoteText(text)
			Expect(err).To(MatchError(journals.ErrInvalidNote))
		}
	})
})
