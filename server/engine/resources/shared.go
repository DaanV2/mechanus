package resources

import (
	"io/fs"
	"strings"
)

// SharedAssetPrefix starts an asset reference into a shared folder. After a pack ID and [PackSeparator] it points
// into the shared folder of that pack.
const SharedAssetPrefix = "shared:/"

// CutPackShared splits a reference to the shared folder of a named pack, such as goblin-caves:shared:/barrel.png.
// It isn't ok for any other reference. The rest isn't checked, it may leave the shared folder.
func CutPackShared(ref string) (pack, rest string, ok bool) {
	pack, rest, ok = strings.Cut(ref, PackSeparator+SharedAssetPrefix)
	if !ok || !ValidID(pack) {
		return "", "", false
	}

	return pack, rest, true
}

// IsSharedAsset reports whether ref points into a shared folder, the only art a token outside a scene can use.
// A pack ID limits it to the shared folder of that pack.
func IsSharedAsset(ref string) bool {
	if _, rest, ok := CutPackShared(ref); ok {
		return below(rest)
	}
	if strings.Contains(ref, PackSeparator+SharedAssetPrefix) {
		return false // Names a pack that can't exist
	}

	rest, ok := strings.CutPrefix(ref, SharedAssetPrefix)

	return ok && below(rest)
}

// below reports whether a path stays inside the folder it starts in.
func below(p string) bool {
	return p != "." && fs.ValidPath(p)
}
