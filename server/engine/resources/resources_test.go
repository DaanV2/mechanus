package resources_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/engine/resources"
)

var _ = Describe("resources", func() {
	DescribeTable("IDs with a pack",
		func(id, pack, local string) {
			gotPack, gotLocal := resources.SplitID(id)
			Expect(gotPack).To(Equal(pack))
			Expect(gotLocal).To(Equal(local))
			Expect(resources.JoinID(pack, local)).To(Equal(id))
		},
		Entry("of the GM", "cave", "", "cave"),
		Entry("of a pack", "goblin-caves:cave", "goblin-caves", "cave"),
		Entry("the shared folder of a pack", "goblin-caves:", "goblin-caves", ""),
	)

	DescribeTable("CutPackShared",
		func(ref, pack, rest string, ok bool) {
			gotPack, gotRest, gotOK := resources.CutPackShared(ref)
			Expect(gotOK).To(Equal(ok))
			Expect(gotPack).To(Equal(pack))
			Expect(gotRest).To(Equal(rest))
		},
		Entry("a named pack", "goblin-caves:shared:/barrel.png", "goblin-caves", "barrel.png", true),
		Entry("no pack", "shared:/barrel.png", "", "", false),
		Entry("an empty pack", ":shared:/barrel.png", "", "", false),
		Entry("an invalid pack", "../caves:shared:/barrel.png", "", "", false),
		Entry("a scene's own asset", "barrel.png", "", "", false),
	)

	DescribeTable("IsSharedAsset",
		func(ref string, expected bool) {
			Expect(resources.IsSharedAsset(ref)).To(Equal(expected))
		},
		Entry("the shared folder", "shared:/props/barrel.png", true),
		Entry("the shared folder of a pack", "goblin-caves:shared:/barrel.png", true),
		Entry("a scene's own asset", "barrel.png", false),
		Entry("the folder itself", "shared:/", false),
		Entry("outside the shared folder", "shared:/../rooms/room.yaml", false),
		Entry("outside the shared folder of a pack", "goblin-caves:shared:/../x.png", false),
		Entry("an invalid pack", "../caves:shared:/barrel.png", false),
		Entry("an invalid pack that looks like a shared reference", "shared:/a:shared:/b.png", false),
	)
})
