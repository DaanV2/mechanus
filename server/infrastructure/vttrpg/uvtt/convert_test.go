package uvtt_test

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/uvtt"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var fixture = filepath.Join("testdata", "cave.dd2vtt")

// roundTrip writes the battle map as a file and reads it the way the server does.
func roundTrip(m *scenes.BattleMap) *scenes.BattleMap {
	GinkgoHelper()

	data, err := json.Marshal(m)
	Expect(err).ToNot(HaveOccurred())
	result, err := scenes.ParseBattleMap(bytes.NewReader(data))
	Expect(err).ToNot(HaveOccurred())

	return result
}

var _ = Describe("Open", func() {
	It("reads a universal vtt file", func() {
		data, err := uvtt.Open(fixture, uvtt.MaxFileSize)
		Expect(err).ToNot(HaveOccurred())

		Expect(data.Resolution.MapSize).To(Equal(uvtt.Vector2{X: 2, Y: 1}))
		Expect(data.Resolution.PixelsPerGrid).To(BeEquivalentTo(16))
		Expect(data.LineOfSight).To(HaveLen(2))
		Expect(data.ObjectsLineOfSight).To(HaveLen(1))
		Expect(data.Portals).To(HaveLen(1))
		Expect(data.Lights).To(HaveLen(1))
		Expect(data.Lights[0].Color).To(Equal("ffeccd8b"))

		config, err := png.DecodeConfig(bytes.NewReader(data.Image))
		Expect(err).ToNot(HaveOccurred())
		Expect([]int{config.Width, config.Height}).To(Equal([]int{32, 16}))
	})

	It("refuses a file over the size limit", func() {
		info, err := os.Stat(fixture)
		Expect(err).ToNot(HaveOccurred())

		_, err = uvtt.Open(fixture, info.Size()-1)
		Expect(err).To(MatchError(uvtt.ErrFileTooLarge))

		_, err = uvtt.Open(fixture, info.Size())
		Expect(err).ToNot(HaveOccurred())
	})

	It("fails on a missing file", func() {
		_, err := uvtt.Open(filepath.Join("testdata", "missing.dd2vtt"), uvtt.MaxFileSize)
		Expect(err).To(MatchError(os.ErrNotExist))
	})

	It("refuses a folder", func() {
		_, err := uvtt.Open("testdata", uvtt.MaxFileSize)
		Expect(err).To(HaveOccurred())
	})

	DescribeTable("refuses content that isn't a universal vtt map", func(content string) {
		file := filepath.Join(GinkgoT().TempDir(), "broken.dd2vtt")
		Expect(os.WriteFile(file, []byte(content), 0o600)).To(Succeed())

		_, err := uvtt.Open(file, uvtt.MaxFileSize)
		Expect(err).To(MatchError(uvtt.ErrInvalidMap))
	},
		Entry("empty", ""),
		Entry("not json", "PNG"),
		Entry("cut off", `{"format": 0.3, "image": "iVBOR`),
		Entry("image that isn't base64", `{"image": "not base64!"}`),
		Entry("wrong type", `{"resolution": {"pixels_per_grid": "70"}}`),
	)
})

var _ = Describe("MapData", func() {
	var data *uvtt.MapData

	BeforeEach(func() {
		var err error
		data, err = uvtt.Open(fixture, uvtt.MaxFileSize)
		Expect(err).ToNot(HaveOccurred())
	})

	It("converts to a battle map with the grid and image of the file", func() {
		m, err := data.BattleMap("Cave", "images/cave.png")
		Expect(err).ToNot(HaveOccurred())

		Expect(roundTrip(m)).To(Equal(&scenes.BattleMap{
			Version: scenes.BattleMapVersion,
			Name:    "Cave",
			Grid:    scenes.MapGrid{CellSize: 16, Columns: 2, Rows: 1},
			Layers: []scenes.MapLayer{{
				ID:    uvtt.ImageLayerID,
				Kind:  scenes.MapLayerImage,
				Asset: "images/cave.png",
				Size:  &vectors.Vector2D{X: 2, Y: 1},
			}},
		}))
	})

	It("covers a part of a square with a whole one, and keeps the size of the image", func() {
		data.Resolution.MapSize = uvtt.Vector2{X: 2.5, Y: 3.0000000001}

		m, err := data.BattleMap("Cave", "images/cave.png")
		Expect(err).ToNot(HaveOccurred())
		Expect(m.Grid.Columns).To(Equal(3))
		Expect(m.Grid.Rows).To(Equal(3))
		Expect(m.Layers[0].Size.X).To(Equal(2.5))
	})

	DescribeTable("refuses a size that makes no sense", func(width, height, pixelsPerGrid float64) {
		data.Resolution.MapSize = uvtt.Vector2{X: width, Y: height}
		data.Resolution.PixelsPerGrid = pixelsPerGrid

		_, err := data.BattleMap("Cave", "images/cave.png")
		Expect(err).To(MatchError(uvtt.ErrInvalidMap))
	},
		Entry("no width", 0.0, 1.0, 70.0),
		Entry("negative height", 1.0, -1.0, 70.0),
		Entry("too wide", float64(uvtt.MaxMapSquares+1), 1.0, 70.0),
		Entry("huge height", 1.0, 1e300, 70.0),
		Entry("no pixels per grid", 1.0, 1.0, 0.0),
		Entry("negative pixels per grid", 1.0, 1.0, -70.0),
		Entry("too many pixels per grid", 1.0, 1.0, float64(uvtt.MaxPixelsPerGrid+1)),
	)

	DescribeTable("takes the image type from its content", func(content, extension string) {
		data.Image = []byte(content)

		Expect(data.ImageExtension()).To(Equal(extension))
	},
		Entry("png", "\x89PNG\r\n\x1a\n", ".png"),
		Entry("jpeg", "\xff\xd8\xff\xe0", ".jpg"),
		Entry("webp", "RIFF\x00\x00\x00\x00WEBPVP8 ", ".webp"),
	)

	DescribeTable("refuses an image it doesn't know", func(content string) {
		data.Image = []byte(content)

		_, err := data.ImageExtension()
		Expect(err).To(MatchError(uvtt.ErrInvalidMap))
	},
		Entry("none", ""),
		Entry("text", "hello"),
		Entry("svg", "<svg xmlns=\"http://www.w3.org/2000/svg\"/>"),
		Entry("html", "<html><script></script></html>"),
	)

	It("names what a battle map can't hold", func() {
		data.Resolution.MapOrigin = uvtt.Vector2{X: 1, Y: 2}

		Expect(data.Dropped()).To(Equal([]string{
			"walls (line_of_sight): 2",
			"object walls (objects_line_of_sight): 1",
			"doors and windows (portals): 1",
			"lights: 1",
			`ambient light: "ffffffff"`,
			"the note that lighting is baked into the image (baked_lighting)",
			"map origin: 1, 2",
		}))
	})

	It("names nothing when nothing is lost", func() {
		Expect((&uvtt.MapData{}).Dropped()).To(BeEmpty())
	})
})

var _ = Describe("Dungeondraft export", func() {
	// The export of a real map, shared with the browser tests
	export := filepath.Join("..", "..", "..", "..", "tests", "test-data", "maps", "test-map.dd2vtt")

	It("converts", func() {
		if _, err := os.Stat(export); os.IsNotExist(err) {
			Skip("test data of the repository is not available")
		}

		data, err := uvtt.Open(export, uvtt.MaxFileSize)
		Expect(err).ToNot(HaveOccurred())
		m, err := data.BattleMap("test-map", "images/test-map.png")
		Expect(err).ToNot(HaveOccurred())
		Expect(roundTrip(m).Grid).To(Equal(scenes.MapGrid{CellSize: 300, Columns: 16, Rows: 11}))
		Expect(data.ImageExtension()).To(Equal(".png"))
		Expect(data.Lights).To(HaveLen(5))

		config, err := png.DecodeConfig(bytes.NewReader(data.Image))
		Expect(err).ToNot(HaveOccurred())
		Expect([]int{config.Width, config.Height}).To(Equal([]int{16 * 300, 11 * 300}))
	})
})
