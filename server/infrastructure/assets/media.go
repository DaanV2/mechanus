package assets

import (
	"mime"
	"net/url"
	"path"
	"strings"
)

// mediaTypes are the files that can be managed as assets, by lower case extension. They are listed here as the
// MIME types a system knows differ: a minimal container image knows no video types at all.
var mediaTypes = map[string]string{
	".avif": "image/avif",
	".gif":  "image/gif",
	".jpeg": "image/jpeg",
	".jpg":  "image/jpeg",
	".mp4":  "video/mp4",
	".png":  "image/png",
	".svg":  "image/svg+xml",
	".webm": "video/webm",
	".webp": "image/webp",
}

// mediaType returns the MIME type of a file or URL, empty when unknown.
func mediaType(p string) string {
	if u, err := url.Parse(p); err == nil {
		p = u.Path
	}

	ext := path.Ext(p)
	if t, ok := mediaTypes[strings.ToLower(ext)]; ok {
		return t
	}

	return mime.TypeByExtension(ext)
}

// IsImage reports whether a file name is that of an image screens can show.
func IsImage(name string) bool {
	t, ok := mediaTypes[strings.ToLower(path.Ext(name))]

	return ok && strings.HasPrefix(t, "image/")
}
