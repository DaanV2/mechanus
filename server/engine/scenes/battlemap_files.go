package scenes

import "errors"

// ErrBattleMapExists is returned when writing a battle map would replace a file that is there.
var ErrBattleMapExists = errors.New("the battle map or its image already exists")

// WriteMode says what writing a battle map may do to the files in the folder of its scene.
type WriteMode int

// Write mode constants.
const (
	KeepExisting    WriteMode = iota // KeepExisting refuses to write when one of the files is there.
	ReplaceExisting                  // ReplaceExisting overwrites the files that are written.
	EmptyFolder                      // EmptyFolder removes everything in the scene's folder first.
)

// BattleMapFiles is a battle map to write into the folder of a scene, with the image it shows. Both paths are
// relative to that folder, the way the map refers to the image.
type BattleMapFiles struct {
	MapPath   string // Where the map file goes, ending in [BattleMapExtension]
	Map       *BattleMap
	ImagePath string // Empty for a map that shows shared textures instead of an image of its own
	Image     []byte
	Mode      WriteMode
}

// WrittenBattleMap tells what writing a battle map did to what was in the folder of the scene.
type WrittenBattleMap struct {
	Replaced []string // Files that were overwritten
	Removed  []string // Files and folders that were removed to empty the folder, folders end in a slash
}
