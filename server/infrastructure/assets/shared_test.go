package assets_test

import (
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Manager.WriteShared", func() {
	var (
		dir     string
		manager *assets.Manager
	)

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		manager = assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), knownScenes{}, 64)
	})

	It("writes a file with its folders and replaces it the next time", func() {
		Expect(manager.WriteShared("dungeondraft/walls/wood.png", []byte("one"))).To(Succeed())
		Expect(manager.WriteShared("dungeondraft/walls/wood.png", []byte("two"))).To(Succeed())

		got, err := os.ReadFile(filepath.Join(dir, "shared", "dungeondraft", "walls", "wood.png")) // #nosec G304 -- a temporary folder
		Expect(err).ToNot(HaveOccurred())
		Expect(string(got)).To(Equal("two"))

		entries, err := os.ReadDir(filepath.Join(dir, "shared", "dungeondraft", "walls"))
		Expect(err).ToNot(HaveOccurred())
		Expect(entries).To(HaveLen(1), "no temporary file is left behind")
	})

	DescribeTable("refuses names that leave the shared folder",
		func(name string) {
			Expect(manager.WriteShared(name, []byte("x"))).To(MatchError(assets.ErrInvalidAsset))
		},
		Entry("parent", "../escape.png"),
		Entry("nested parent", "a/../../escape.png"),
		Entry("absolute", "/etc/passwd"),
		Entry("backslash", `a\b.png`),
		Entry("empty", ""),
	)
})
