package dungeondraft

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"

	"golang.org/x/image/webp"
)

const (
	stexMagic = "GDST"
	// The magic, then the size, flags and format fields, then the number of mipmaps.
	stexHeaderSize = 4 + 8 + 4 + 4 + 4
	// Each image is a size, a 4 byte type and the data.
	stexImageHeader = 4 + 4
)

// ErrUnsupportedTexture is returned for textures that aren't stored as PNG or lossless WebP, such as GPU compressed ones.
var ErrUnsupportedTexture = errors.New("unsupported texture encoding")

// DecodeTexture decodes a Godot 3 stream texture (.stex) into an image: the first of its images, which is the
// full size one.
func DecodeTexture(data []byte) (image.Image, error) {
	if len(data) < stexHeaderSize+stexImageHeader || string(data[:4]) != stexMagic {
		return nil, fmt.Errorf("%w: not a stream texture", ErrUnsupportedTexture)
	}
	if binary.LittleEndian.Uint32(data[stexHeaderSize-4:]) == 0 {
		return nil, fmt.Errorf("%w: no image", ErrUnsupportedTexture)
	}

	rest := data[stexHeaderSize:]
	size := int(binary.LittleEndian.Uint32(rest)) // Counts the type
	token := string(rest[4:8])
	// Compared as int64 first, so a large size can't overflow on a 32 bit build
	if size < 4 || int64(size) > int64(len(rest)-4) {
		return nil, fmt.Errorf("%w: truncated", ErrUnsupportedTexture)
	}
	body := rest[stexImageHeader : 4+size]

	switch token {
	case "PNG ":
		return png.Decode(bytes.NewReader(body))
	case "WEBP":
		return webp.Decode(bytes.NewReader(body))
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedTexture, token)
	}
}

// EncodePNG encodes an image as PNG.
func EncodePNG(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, fmt.Errorf("encoding png: %w", err)
	}

	return b.Bytes(), nil
}
