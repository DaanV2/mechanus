package secrets_test

import (
	"bytes"

	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Box", func() {
	var (
		key   = bytes.Repeat([]byte{1}, secrets.KeySize)
		value = []byte("hue-app-key")
	)

	newBox := func(key []byte, encrypt bool) *secrets.Box {
		GinkgoHelper()
		box, err := secrets.NewBox(key, encrypt)
		Expect(err).ToNot(HaveOccurred())

		return box
	}

	seal := func() []byte {
		GinkgoHelper()
		sealed, err := newBox(key, true).Seal("app/hue/bridge", value)
		Expect(err).ToNot(HaveOccurred())

		return sealed
	}

	It("opens what it sealed, which holds no readable value", func() {
		sealed := seal()

		Expect(secrets.IsEncrypted(sealed)).To(BeTrue())
		Expect(sealed).ToNot(ContainSubstring(string(value)))
		Expect(newBox(key, true).Open("app/hue/bridge", sealed)).To(Equal(value))
	})

	It("seals the same value differently every time", func() {
		Expect(seal()).ToNot(Equal(seal()))
	})

	It("refuses the value of another entry", func() {
		_, err := newBox(key, true).Open("app/hue/other", seal())
		Expect(err).To(MatchError(secrets.ErrCorrupted))
	})

	It("refuses a changed value", func() {
		sealed := seal()
		sealed[len(sealed)-1] ^= 1

		_, err := newBox(key, true).Open("app/hue/bridge", sealed)
		Expect(err).To(MatchError(secrets.ErrCorrupted))
	})

	It("names another key and a missing key", func() {
		_, err := newBox(bytes.Repeat([]byte{2}, secrets.KeySize), true).Open("app/hue/bridge", seal())
		Expect(err).To(MatchError(secrets.ErrWrongKey))

		_, err = newBox(nil, false).Open("app/hue/bridge", seal())
		Expect(err).To(MatchError(secrets.ErrKeyMissing))
	})

	It("leaves values plain with encryption off, and still reads sealed ones with the key", func() {
		box := newBox(key, false)

		Expect(box.Seal("app/hue/bridge", value)).To(Equal(value))
		Expect(box.Open("app/hue/bridge", value)).To(Equal(value))
		Expect(box.Open("app/hue/bridge", seal())).To(Equal(value))
	})
})
