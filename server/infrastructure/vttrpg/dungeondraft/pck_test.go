package dungeondraft_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stex wraps an encoded image the way Godot 3 stores a texture.
func stex(token string, body []byte) []byte {
	b := &bytes.Buffer{}
	b.WriteString("GDST")
	for _, v := range []uint16{4, 0, 4, 0} {
		_ = binary.Write(b, binary.LittleEndian, v)
	}
	for _, v := range []uint32{6, 0x07200000, 1, uint32(len(body)) + 4} { //nolint:gosec // G115 tiny test texture
		_ = binary.Write(b, binary.LittleEndian, v)
	}
	b.WriteString(token)
	b.Write(body)

	return b.Bytes()
}

func pngBytes(c color.Color) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			img.Set(x, y, c)
		}
	}
	b := &bytes.Buffer{}
	Expect(png.Encode(b, img)).To(Succeed())

	return b.Bytes()
}

// buildPackage writes a godot 3 package holding the files.
func buildPackage(files map[string][]byte, order []string) string {
	GinkgoHelper()
	var dir, data bytes.Buffer
	_ = binary.Write(&dir, binary.LittleEndian, uint32(len(order))) //nolint:gosec // G115 a few test files
	// The directory is as long as: header (88 bytes) and an entry per file
	size := 4 + 4*4 + 16*4 + 4
	for _, name := range order {
		size += 4 + padded(name) + 8 + 8 + 16
	}
	for _, name := range order {
		_ = binary.Write(&dir, binary.LittleEndian, uint32(padded(name))) //nolint:gosec // G115 short test names
		dir.WriteString(name)
		dir.Write(make([]byte, padded(name)-len(name)))
		_ = binary.Write(&dir, binary.LittleEndian, uint64(size+data.Len())) //nolint:gosec // G115 sizes are positive
		_ = binary.Write(&dir, binary.LittleEndian, uint64(len(files[name])))
		dir.Write(make([]byte, 16))
		data.Write(files[name])
	}

	out := &bytes.Buffer{}
	out.WriteString("GDPC")
	for _, v := range []uint32{1, 3, 4, 2} {
		_ = binary.Write(out, binary.LittleEndian, v)
	}
	out.Write(make([]byte, 16*4))
	// dir starts with the count, which sits after the reserved block
	out.Write(dir.Bytes())
	out.Write(data.Bytes())

	file := filepath.Join(GinkgoT().TempDir(), "Dungeondraft.pck")
	Expect(os.WriteFile(file, out.Bytes(), 0o600)).To(Succeed())

	return file
}

func padded(name string) int { return (len(name) + 3) &^ 3 }

func importOf(stexName, source string) []byte {
	return []byte("[remap]\n\nimporter=\"texture\"\ntype=\"StreamTexture\"\npath=\"res://.import/" + stexName +
		".stex\"\n\n[deps]\n\nsource_file=\"" + source + "\"\n")
}

var _ = Describe("Archive", func() {
	var pck string
	// A 1x1 lossless webp
	webp, _ := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")

	BeforeEach(func() {
		files := map[string][]byte{
			"res://textures/walls/wood.png.import":   importOf("wood", "res://textures/walls/wood.png"),
			"res://.import/wood.stex":                stex("PNG ", pngBytes(color.RGBA{R: 200, A: 255})),
			"res://textures/objects/pot.png.import":  importOf("pot", "res://textures/objects/pot.png"),
			"res://.import/pot.stex":                 stex("WEBP", webp),
			"res://textures/terrain/vram.png.import": importOf("gone", "res://textures/terrain/vram.png"),
			"res://scenes/main.tscn":                 []byte("not a texture"),
			"res://textures/other.import":            []byte("importer=\"keep\"\n"),
			"res://textures/lights/soft.jpg.import":  importOf("soft", "res://textures/lights/soft.jpg"),
			"res://.import/soft.stex":                stex("PNG ", pngBytes(color.RGBA{B: 255, A: 255})),
			"res://textures/dd/escape.png.import":    importOf("soft", "res://textures/../escape.png"),
		}
		order := make([]string, 0, len(files))
		for name := range files {
			order = append(order, name)
		}
		pck = buildPackage(files, order)
	})

	It("lists the textures that can be ported, and why others can't", func() {
		a, err := dungeondraft.OpenArchive(pck)
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(a.Close)

		textures, skipped := a.Textures()
		names := make([]string, 0, len(textures))
		for _, t := range textures {
			names = append(names, t.Name)
		}
		Expect(names).To(ConsistOf(
			"dungeondraft/walls/wood.png", "dungeondraft/objects/pot.png", "dungeondraft/lights/soft.png"))
		Expect(skipped).To(HaveLen(2)) // vram (no converted file) and the escaping path
	})

	It("decodes png and webp textures to png", func() {
		a, err := dungeondraft.OpenArchive(pck)
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(a.Close)

		textures, _ := a.Textures()
		for _, t := range textures {
			data, err := a.PNG(t)
			Expect(err).ToNot(HaveOccurred(), t.Name)
			_, err = png.Decode(bytes.NewReader(data))
			Expect(err).ToNot(HaveOccurred(), t.Name)
		}
	})

	It("refuses files that aren't a godot 3 package", func() {
		file := filepath.Join(GinkgoT().TempDir(), "x.pck")
		Expect(os.WriteFile(file, []byte("GDPC\x02\x00\x00\x00"+string(make([]byte, 100))), 0o600)).To(Succeed())

		_, err := dungeondraft.OpenArchive(file)
		Expect(err).To(MatchError(dungeondraft.ErrInvalidArchive))

		Expect(os.WriteFile(file, []byte("hello"), 0o600)).To(Succeed())
		_, err = dungeondraft.OpenArchive(file)
		Expect(err).To(MatchError(dungeondraft.ErrInvalidArchive))
	})

	It("refuses textures that aren't stored as an image", func() {
		_, err := dungeondraft.DecodeTexture(stex("DXT5", []byte("xxxx")))
		Expect(err).To(MatchError(dungeondraft.ErrUnsupportedTexture))
		_, err = dungeondraft.DecodeTexture([]byte("GDST"))
		Expect(err).To(MatchError(dungeondraft.ErrUnsupportedTexture))
	})
})

var _ = Describe("SharedName", func() {
	DescribeTable("maps resources to the shared folder",
		func(resource, name string, ok bool) {
			got, found := dungeondraft.SharedName(resource)
			Expect(found).To(Equal(ok))
			Expect(got).To(Equal(name))
		},
		Entry("png", "res://textures/walls/wood.png", "dungeondraft/walls/wood.png", true),
		Entry("webp becomes png", "res://textures/walls/wood.webp", "dungeondraft/walls/wood.png", true),
		Entry("not a texture", "res://scenes/a.png", "", false),
		Entry("escaping", "res://textures/../a.png", "", false),
		Entry("empty", "res://textures/", "", false),
	)
})
