package application_test

import (
	"context"
	"errors"

	"github.com/DaanV2/mechanus/server/application"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type textureSource struct {
	textures []application.SourceTexture
	skipped  []string
}

func (s textureSource) Textures() ([]application.SourceTexture, []string) {
	return s.textures, s.skipped
}

type sharedFiles map[string][]byte

func (s sharedFiles) WriteShared(name string, content []byte) error {
	if name == "unwritable.png" {
		return errors.New("disk full")
	}
	s[name] = content

	return nil
}

func texture(name string, err error) application.SourceTexture {
	return application.SourceTexture{Name: name, PNG: func() ([]byte, error) { return []byte(name), err }}
}

var _ = Describe("TexturePortService", func() {
	It("writes every texture and reports what it skipped and what failed", func() {
		files := sharedFiles{}
		result, err := application.NewTexturePortService(files).Port(context.Background(), textureSource{
			textures: []application.SourceTexture{
				texture("a.png", nil), texture("b.png", nil), texture("broken.png", errors.New("bad data")), texture("unwritable.png", nil),
			},
			skipped: []string{"c: compressed"},
		})
		Expect(err).ToNot(HaveOccurred())

		Expect(result.Written).To(Equal(2))
		Expect(files).To(HaveKey("a.png"))
		Expect(result.Skipped).To(Equal([]string{"c: compressed"}))
		Expect(result.Failed).To(ConsistOf(ContainSubstring("broken.png: bad data"), ContainSubstring("unwritable.png: disk full")))
	})

	It("fails when there is nothing to port", func() {
		_, err := application.NewTexturePortService(sharedFiles{}).Port(context.Background(), textureSource{})
		Expect(err).To(MatchError(application.ErrNoTextures))

		_, err = application.NewTexturePortService(sharedFiles{}).Port(context.Background(),
			textureSource{textures: []application.SourceTexture{texture("x.png", errors.New("bad"))}})
		Expect(err).To(MatchError(application.ErrNoTextures))
	})
})
