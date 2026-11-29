package xformat_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xformat"
)

type item struct {
	Name string `json:"name"`
}

type text struct{ value string }

func (t *text) UnmarshalText(data []byte) error {
	t.value = string(data)

	return nil
}

var _ = Describe("UnmarshalAs", func() {
	It("decodes into a value type", func() {
		result, err := xformat.UnmarshalAs[item]([]byte(`{"name":"cave"}`))

		Expect(err).ToNot(HaveOccurred())
		Expect(result.Name).To(Equal("cave"))
	})

	It("allocates what a pointer type points to", func() {
		result, err := xformat.UnmarshalAs[*item]([]byte(`{"name":"cave"}`))

		Expect(err).ToNot(HaveOccurred())
		Expect(result).To(HaveField("Name", "cave"))
	})

	It("lets the type choose its own format", func() {
		value, err := xformat.UnmarshalAs[text]([]byte("not json"))
		Expect(err).ToNot(HaveOccurred())
		Expect(value.value).To(Equal("not json"))

		pointer, err := xformat.UnmarshalAs[*text]([]byte("not json"))
		Expect(err).ToNot(HaveOccurred())
		Expect(pointer.value).To(Equal("not json"))
	})

	It("returns the zero value on an error", func() {
		result, err := xformat.UnmarshalAs[*item]([]byte("not json"))

		Expect(err).To(HaveOccurred())
		Expect(result).To(BeNil())
	})
})
