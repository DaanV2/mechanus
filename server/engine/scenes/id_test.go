package scenes_test

import (
	"github.com/DaanV2/mechanus/server/engine/scenes"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("IDFromName",
	func(name, id string) {
		Expect(scenes.IDFromName(name)).To(Equal(id))
	},
	Entry("keeps a valid ID", "cave", "cave"),
	Entry("keeps hyphens and underscores of a valid ID", "-cave--2_", "-cave--2_"),
	Entry("spaces", "The Cave", "The-Cave"),
	Entry("punctuation at the end", "The Cave (v2)", "The-Cave-v2"),
	Entry("spaces around a hyphen", "Cave - lower_level", "Cave-lower_level"),
	Entry("letters outside ASCII", "Höhle", "H-hle"),
	Entry("path separators", `..\cave/map`, "cave-map"),
	Entry("nothing usable", "(!)", ""),
	Entry("empty", "", ""),
)
