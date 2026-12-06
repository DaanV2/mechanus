package dungeondraft

import (
	"fmt"
	"path"
	"strings"
)

const (
	// ResourceTextures is the prefix of the paths of Dungeondraft's own textures inside its package and its maps.
	ResourceTextures = "res://textures/"
	// SharedFolder is where ported textures are in the shared assets folder.
	SharedFolder = "dungeondraft"
	// SharedPrefix is the prefix of the asset reference of a ported texture.
	sharedRefPrefix = "shared:/" + SharedFolder + "/"
)

// SharedName returns the path, in the shared assets folder, of a Dungeondraft texture, such as
// dungeondraft/walls/wood.png for res://textures/walls/wood.png. False when the path is not one of the textures.
// Ported textures are always PNG, whatever format they had.
func SharedName(resource string) (string, bool) {
	rel, ok := strings.CutPrefix(resource, ResourceTextures)
	if !ok || rel == "" || strings.Contains(rel, "..") || strings.ContainsAny(rel, `\:`) {
		return "", false
	}
	rel = path.Clean(rel)
	rel = strings.TrimSuffix(rel, path.Ext(rel)) + ".png"

	return path.Join(SharedFolder, rel), true
}

// SharedRef returns the asset reference of a ported texture, such as shared:/dungeondraft/walls/wood.png.
func SharedRef(resource string) (string, bool) {
	name, ok := SharedName(resource)
	if !ok {
		return "", false
	}

	return "shared:/" + name, true
}

// importInfo is what the .import file next to a resource says.
type importInfo struct {
	importer string // texture for images
	path     string // Where the converted resource is
	source   string // The original file
}

// parseImport reads the fields of a Godot .import file that are needed to find a texture.
func parseImport(data []byte) importInfo {
	var info importInfo
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)
		switch key {
		case "importer":
			info.importer = value
		case "path":
			info.path = value
		case "source_file":
			info.source = value
		}
	}

	return info
}

// Texture is a texture of Dungeondraft's own assets.
type Texture struct {
	Name     string // The path in the shared folder, see [SharedName]
	Resource string // The path inside Dungeondraft
	stex     string // The converted file in the package
}

// Textures lists the textures in a package that can be ported. Textures stored in other ways than as an image
// (compressed for the GPU only) are returned as skipped, with the reason.
func (a *Archive) Textures() (textures []Texture, skipped []string) {
	for _, name := range a.names {
		if !strings.HasPrefix(name, ResourceTextures) || !strings.HasSuffix(name, ".import") {
			continue
		}
		data, err := a.Read(name)
		if err != nil {
			skipped = append(skipped, fmt.Sprintf("%s: %v", name, err))

			continue
		}
		info := parseImport(data)
		if info.importer != "texture" {
			continue
		}
		shared, ok := SharedName(info.source)
		if !ok || !a.Has(info.path) {
			skipped = append(skipped, fmt.Sprintf("%s: no usable image", info.source))

			continue
		}
		textures = append(textures, Texture{Name: shared, Resource: info.source, stex: info.path})
	}

	return textures, skipped
}

// PNG decodes the texture and returns it as PNG.
func (a *Archive) PNG(t Texture) ([]byte, error) {
	data, err := a.Read(t.stex)
	if err != nil {
		return nil, err
	}
	img, err := DecodeTexture(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", t.Resource, err)
	}

	return EncodePNG(img)
}
