package xyaml_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xyaml"
)

var _ = Describe("xyaml", func() {
	It("indents with two spaces", func() {
		data, err := xyaml.MarshalIndent(map[string]any{"grid": map[string]any{"rows": 2}})

		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(Equal("grid:\n  rows: 2\n"))
	})
})
