package uvtt

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xformat"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xos"
)

// MaxFileSize is the size of the largest Universal VTT file that is meant to be read, in bytes.
const MaxFileSize int64 = 512 << 20

// ErrFileTooLarge is returned for files over the size limit.
var ErrFileTooLarge = errors.New("file is too large")

// Open tries to read the file as uvtt and return the data within. The whole file is held in memory, so files
// larger than maxSize bytes are refused, see [MaxFileSize].
func Open(filename string, maxSize int64) (*MapData, error) {
	filename = filepath.Clean(filename)
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("couldn't open file: %s -> %w", filename, err)
	}
	defer xos.CloseOrReport(f, nil)

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("couldn't read file: %s -> %w", filename, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w: not a file", filename, ErrInvalidMap)
	}
	if info.Size() > maxSize {
		return nil, fmt.Errorf("%s: %w: %d bytes, the limit is %d", filename, ErrFileTooLarge, info.Size(), maxSize)
	}

	// The file can grow after it was measured, so reading stops at the limit too
	r, err := xformat.DecodeJSON[MapData](io.LimitReader(f, maxSize))
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %w", filename, ErrInvalidMap, err)
	}

	return r, nil
}
