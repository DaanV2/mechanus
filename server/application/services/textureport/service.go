package textureport

import (
	"context"
	"errors"
	"fmt"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var tracer = otel.Tracer("github.com/DaanV2/mechanus/server/application/services/textureport")

// ErrNoTextures is returned when a source holds no textures to port.
var ErrNoTextures = errors.New("no textures found")

// TexturePortLogger is the logger prefix of the texture port.
const TexturePortLogger logging.Prefixed = "texture-port"

// SourceTexture is a texture of another program's assets.
type SourceTexture struct {
	Name string                 // Path in the shared folder, such as dungeondraft/walls/wood.png
	PNG  func() ([]byte, error) // Decodes the texture
}

// TextureSource is a set of textures to port, such as the assets of an installed Dungeondraft.
type TextureSource interface {
	// Textures lists what can be ported, and what can't with the reason.
	Textures() (textures []SourceTexture, skipped []string)
}

// SharedWriter replaces files in the shared assets folder.
type SharedWriter interface {
	WriteShared(name string, content []byte) error
}

// PortedTextures tells what a port did.
type PortedTextures struct {
	Written int
	Skipped []string // Textures that can't be ported, with the reason
	Failed  []string // Textures that failed to decode or write, with the reason
}

// Service copies textures of other programs into the shared assets folder, so maps imported from them
// can show them.
type Service struct {
	shared SharedWriter
}

// NewService creates a new Service.
func NewService(shared SharedWriter) *Service {
	return &Service{shared: shared}
}

// Port writes every texture of the source to the shared folder, replacing the ones that are there. A texture that
// fails is reported and doesn't stop the others.
func (s *Service) Port(ctx context.Context, source TextureSource) (*PortedTextures, error) {
	ctx, span := tracer.Start(ctx, "texture_port.Port")
	defer span.End()
	textures, skipped := source.Textures()
	if len(textures) == 0 {
		err := ErrNoTextures
		xtrace.Fail(span, err)

		return nil, err
	}

	result := &PortedTextures{Skipped: skipped}
	for _, t := range textures {
		data, err := t.PNG()
		if err == nil {
			err = s.shared.WriteShared(t.Name, data)
		}
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", t.Name, err))
			TexturePortLogger.Warn(ctx, "Could not port texture", "texture", t.Name, "error", err)

			continue
		}
		result.Written++
	}

	span.SetAttributes(attribute.Int("texture.count", result.Written), attribute.Int("texture.failed", len(result.Failed)))
	if result.Written == 0 {
		err := fmt.Errorf("%w: all %d failed, the first: %s", ErrNoTextures, len(result.Failed), result.Failed[0])
		xtrace.Fail(span, err)

		return nil, err
	}
	TexturePortLogger.Info(ctx, "Ported textures", "written", result.Written, "skipped", len(result.Skipped), "failed", len(result.Failed))

	return result, nil
}
