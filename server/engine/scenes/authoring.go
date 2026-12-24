package scenes

import "errors"

var (
	// ErrConfigChanged is returned when saving a config file that changed since it was read.
	ErrConfigChanged = errors.New("the file changed since it was read")
	// ErrConfigExists is returned when creating a config file for an ID that is taken.
	ErrConfigExists = errors.New("already exists")
	// ErrConfigReadOnly is returned when saving a scene that can't be written, such as one of a content pack.
	ErrConfigReadOnly = errors.New("read only")
	// ErrSceneActive is returned when deleting the scene that is being played.
	ErrSceneActive = errors.New("the scene is being played")
	// ErrConfigUnreadable is returned when the file to edit exists but can't be loaded.
	ErrConfigUnreadable = errors.New("the file can't be loaded, fix it by hand")
)
