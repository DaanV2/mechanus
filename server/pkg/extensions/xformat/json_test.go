package xformat_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xformat"
)

type item struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

var _ = Describe("JSON", func() {
	cave := item{Name: "cave", Count: 2}

	Describe("decoding from a reader", func() {
		It("reads one value", func() {
			result, err := xformat.DecodeJSON[item](strings.NewReader(`{"name":"cave","count":2} trailing`))

			Expect(err).ToNot(HaveOccurred())
			Expect(*result).To(Equal(cave))
		})

		It("ignores unknown fields, unless strict", func() {
			const content = `{"name":"cave","colour":"red"}`

			result, err := xformat.DecodeJSON[item](strings.NewReader(content))
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Name).To(Equal("cave"))

			result, err = xformat.DecodeStrictJSON[item](strings.NewReader(content))
			Expect(err).To(MatchError(ContainSubstring("colour")))
			Expect(result).To(BeNil())
		})

		It("fails on invalid JSON", func() {
			result, err := xformat.DecodeJSON[item](strings.NewReader(`{"name":`))

			Expect(err).To(HaveOccurred())
			Expect(result).To(BeNil())
		})
	})

	Describe("files", func() {
		var file string

		BeforeEach(func() {
			file = filepath.Join(GinkgoT().TempDir(), "item.json")
		})

		It("reads back what it wrote", func() {
			Expect(xformat.WriteJSONFile(file, cave)).To(Succeed())

			result, err := xformat.ReadJSONFile[item](file)

			Expect(err).ToNot(HaveOccurred())
			Expect(*result).To(Equal(cave))
		})

		It("keeps the cause of a missing file", func() {
			_, err := xformat.ReadJSONFile[item](file)

			Expect(err).To(MatchError(fs.ErrNotExist))
		})

		It("refuses a file with more than the value", func() {
			Expect(os.WriteFile(file, []byte(`{"name":"cave"} trailing`), 0o600)).To(Succeed())

			_, err := xformat.ReadJSONFile[item](file)

			Expect(err).To(HaveOccurred())
		})

		It("doesn't create a file for a value that can't be encoded", func() {
			Expect(xformat.WriteJSONFile(file, func() {})).ToNot(Succeed())
			Expect(file).ToNot(BeAnExistingFile())
		})
	})

	It("indents with two spaces", func() {
		data, err := xformat.MarshalIndentJSON(cave)

		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(Equal("{\n  \"name\": \"cave\",\n  \"count\": 2\n}"))
	})

	Describe("converting", func() {
		It("converts between types with the same field names", func() {
			var doc map[string]any
			Expect(xformat.ConvertJSON(cave, &doc)).To(Succeed())
			Expect(doc).To(HaveKeyWithValue("name", "cave"))

			var result item
			Expect(xformat.ConvertJSON(doc, &result)).To(Succeed())
			Expect(result).To(Equal(cave))
		})

		It("fails when the types don't match", func() {
			var doc map[string]any

			Expect(xformat.ConvertJSON([]int{1}, &doc)).ToNot(Succeed())
		})
	})
})
