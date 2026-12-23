package components

import (
	"fmt"
	"os"

	"github.com/DaanV2/mechanus/server/application"
	"github.com/DaanV2/mechanus/server/infrastructure/assets"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
	"github.com/DaanV2/mechanus/server/infrastructure/vttrpg/dungeondraft"
)

// BuildTexturePortService wires the port of textures into the shared assets of the app config folder.
func BuildTexturePortService() (*application.TexturePortService, error) {
	dir, err := paths.GetAppConfigDir()
	if err != nil {
		return nil, fmt.Errorf("app config dir: %w", err)
	}
	folders := assets.NewManager(dir, assets.NewStore(os.DirFS(dir)), nil, assets.MaxUploadSize())

	return application.NewTexturePortService(folders), nil
}

// DungeondraftTextures opens the installation of Dungeondraft in dir, empty to find it in the usual places, as a
// source of textures. Close the source when done, and use its Path to tell where the textures came from.
func DungeondraftTextures(dir string) (*DungeondraftSource, error) {
	file, err := dungeondraft.FindArchive(dir)
	if err != nil {
		return nil, err
	}
	archive, err := dungeondraft.OpenArchive(file)
	if err != nil {
		return nil, err
	}

	return &DungeondraftSource{Path: file, archive: archive}, nil
}

// DungeondraftSource is the package of an installed Dungeondraft as a [application.TextureSource].
type DungeondraftSource struct {
	Path    string // The package that is read
	archive *dungeondraft.Archive
}

// Textures lists the textures of the package.
func (s *DungeondraftSource) Textures() (textures []application.SourceTexture, skipped []string) {
	found, skipped := s.archive.Textures()
	textures = make([]application.SourceTexture, 0, len(found))
	for _, t := range found {
		textures = append(textures, application.SourceTexture{Name: t.Name, PNG: func() ([]byte, error) { return s.archive.PNG(t) }})
	}

	return textures, skipped
}

// Close closes the package.
func (s *DungeondraftSource) Close() error {
	return s.archive.Close()
}
