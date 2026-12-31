package color_test

import (
	"github.com/DaanV2/mechanus/server/engine/color"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("RGB", func() {
	DescribeTable("temperature",
		func(hex string, low, high int) {
			rgb, err := color.Parse(hex)
			Expect(err).ToNot(HaveOccurred())
			kelvin, ok := rgb.Temperature()
			Expect(ok).To(BeTrue())
			Expect(kelvin).To(BeNumerically(">=", low))
			Expect(kelvin).To(BeNumerically("<=", high))
		},
		Entry("red is the warmest", "#ff0000", color.MinTemperature, color.MinTemperature),
		Entry("white is cool", "#ffffff", 6200, color.MaxTemperature),
		Entry("blue is the coolest", "#3344aa", color.MaxTemperature, color.MaxTemperature),
	)

	It("has no temperature for black", func() {
		_, ok := color.RGB{}.Temperature()
		Expect(ok).To(BeFalse())
	})

	DescribeTable("refuses what is not a hex code",
		func(hex string) {
			_, err := color.Parse(hex)
			Expect(err).To(MatchError(color.ErrInvalid))
		},
		Entry("empty", ""),
		Entry("short", "#fff"),
		Entry("no hash", "ff00000"),
		Entry("not hex", "#gg0000"),
		Entry("signed", "#+f0000"),
	)
})

var _ = Describe("XY", func() {
	DescribeTable("of the primaries and white",
		func(rgb color.RGB, x, y float64) {
			xy, ok := rgb.XY()
			Expect(ok).To(BeTrue())
			Expect(xy.X).To(BeNumerically("~", x, 0.001))
			Expect(xy.Y).To(BeNumerically("~", y, 0.001))
		},
		Entry("red", color.RGB{R: 255}, 0.640, 0.330),
		Entry("green", color.RGB{G: 255}, 0.300, 0.600),
		Entry("blue", color.RGB{B: 255}, 0.150, 0.060),
		Entry("white", color.RGB{R: 255, G: 255, B: 255}, 0.3127, 0.3290),
	)

	It("has none for black", func() {
		_, ok := color.RGB{}.XY()
		Expect(ok).To(BeFalse())
	})
})
