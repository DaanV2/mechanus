package auditlog_test

import (
	"os"
	"path/filepath"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/auditlog"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Writer", func() {
	var (
		dir string
		at  time.Time
	)

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		at = time.Date(2027, 1, 2, 15, 4, 5, 0, time.UTC)
	})

	// files returns the content of the log files of the campaign, by name
	files := func(campaignID string) map[string]string {
		GinkgoHelper()
		folder := filepath.Join(dir, campaignID, "logs")
		entries, err := os.ReadDir(folder)
		Expect(err).ToNot(HaveOccurred())
		result := map[string]string{}
		for _, e := range entries {
			data, err := os.ReadFile(filepath.Join(folder, e.Name())) //nolint:gosec // A folder of the test
			Expect(err).ToNot(HaveOccurred())
			result[e.Name()] = string(data)
		}

		return result
	}

	It("names a file after its first line and keeps appending to it", func() {
		writer := auditlog.NewWriter(dir, auditlog.MaxFileSize)
		Expect(writer.Append("one", at, []byte("a"))).To(Succeed())
		Expect(writer.Append("one", at.Add(time.Hour), []byte("b"))).To(Succeed())
		Expect(writer.Append("two", at, []byte("c"))).To(Succeed())

		Expect(files("one")).To(Equal(map[string]string{"20270102T150405.000000000Z.log": "a\nb\n"}))
		Expect(files("two")).To(Equal(map[string]string{"20270102T150405.000000000Z.log": "c\n"}))
	})

	It("starts a new file when one is full, and removes none", func() {
		writer := auditlog.NewWriter(dir, 6)
		for i, line := range []string{"aa", "bb", "cc", "a line longer than a file", "dd"} {
			Expect(writer.Append("one", at.Add(time.Duration(i)*time.Second), []byte(line))).To(Succeed())
		}

		Expect(files("one")).To(Equal(map[string]string{
			"20270102T150405.000000000Z.log": "aa\nbb\n",
			"20270102T150407.000000000Z.log": "cc\n",
			"20270102T150408.000000000Z.log": "a line longer than a file\n",
			"20270102T150409.000000000Z.log": "dd\n",
		}))
	})

	It("continues the newest file after a restart, also one that ends halfway a line", func() {
		Expect(auditlog.NewWriter(dir, 6).Append("one", at, []byte("aaaaa"))).To(Succeed())
		Expect(auditlog.NewWriter(dir, 100).Append("one", at.Add(time.Second), []byte("b"))).To(Succeed())
		newest := filepath.Join(dir, "one", "logs", "20270102T150405.000000000Z.log")
		Expect(os.WriteFile(newest, []byte("half"), 0o600)).To(Succeed())

		Expect(auditlog.NewWriter(dir, 100).Append("one", at.Add(time.Minute), []byte("c"))).To(Succeed())

		Expect(files("one")).To(Equal(map[string]string{"20270102T150405.000000000Z.log": "half\nc\n"}))
	})

	It("refuses an ID that leads out of its folder", func() {
		writer := auditlog.NewWriter(dir, auditlog.MaxFileSize)
		for _, id := range []string{"", "..", "../one", `a\b`} {
			Expect(writer.Append(id, at, []byte("a"))).To(MatchError(auditlog.ErrInvalidCampaignID))
		}
	})
})
