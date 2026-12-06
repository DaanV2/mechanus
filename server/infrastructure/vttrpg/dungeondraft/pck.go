package dungeondraft

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	pckMagic       = "GDPC"
	pckVersion     = 1 // Godot 3, which Dungeondraft is built on
	pckReserved    = 16
	pckMaxEntries  = 1_000_000
	pckMaxPathLen  = 4096
	pckEntryFooter = 8 + 8 + 16 // offset, size, md5

	// MaxEntrySize is the largest file read from an archive, in bytes.
	MaxEntrySize = 64 << 20
)

// ErrInvalidArchive is returned for files that aren't a Godot 3 package.
var ErrInvalidArchive = errors.New("not a godot 3 package (.pck)")

type pckEntry struct {
	offset, size int64
}

// Archive is a Godot package (.pck): the file Dungeondraft keeps its assets in.
type Archive struct {
	file    *os.File
	size    int64
	entries map[string]pckEntry
	names   []string
}

// OpenArchive opens a Godot 3 package (format version 1) and reads its directory. Close it when done.
func OpenArchive(filename string) (*Archive, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("opening archive: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("reading archive: %w", err), f.Close())
	}

	a := &Archive{file: f, size: info.Size(), entries: map[string]pckEntry{}}
	if err := a.readDirectory(); err != nil {
		return nil, errors.Join(fmt.Errorf("%s: %w", filename, err), f.Close())
	}

	return a, nil
}

func (a *Archive) readDirectory() error {
	r := io.NewSectionReader(a.file, 0, a.size)
	var head struct {
		Magic    [4]byte
		Version  uint32
		Major    uint32
		Minor    uint32
		Patch    uint32
		Reserved [pckReserved]uint32
		Count    uint32
	}
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil || string(head.Magic[:]) != pckMagic {
		return ErrInvalidArchive
	}
	if head.Version != pckVersion {
		return fmt.Errorf("%w: format version %d, expected %d", ErrInvalidArchive, head.Version, pckVersion)
	}
	if head.Count > pckMaxEntries {
		return fmt.Errorf("%w: %d files", ErrInvalidArchive, head.Count)
	}

	for range head.Count {
		var length uint32
		if err := binary.Read(r, binary.LittleEndian, &length); err != nil || length > pckMaxPathLen {
			return fmt.Errorf("%w: unreadable directory", ErrInvalidArchive)
		}
		// The path is padded with zeros to a multiple of 4 bytes
		name := make([]byte, length)
		if _, err := io.ReadFull(r, name); err != nil {
			return fmt.Errorf("%w: unreadable directory", ErrInvalidArchive)
		}
		var footer struct {
			Offset, Size uint64
			MD5          [16]byte
		}
		if err := binary.Read(r, binary.LittleEndian, &footer); err != nil {
			return fmt.Errorf("%w: unreadable directory", ErrInvalidArchive)
		}
		if footer.Offset > uint64(a.size) || footer.Size > uint64(a.size)-footer.Offset { //nolint:gosec // G115 size of an open file
			return fmt.Errorf("%w: a file lies outside the package", ErrInvalidArchive)
		}

		p := strings.TrimRight(string(name), "\x00")
		a.entries[p] = pckEntry{offset: int64(footer.Offset), size: int64(footer.Size)} //nolint:gosec // G115 checked above
		a.names = append(a.names, p)
	}

	return nil
}

// Names lists the paths of the files, such as res://textures/walls/wood.png.import, in package order.
func (a *Archive) Names() []string {
	return a.names
}

// Has reports whether the package holds a file.
func (a *Archive) Has(name string) bool {
	_, ok := a.entries[name]

	return ok
}

// Read returns the content of a file.
func (a *Archive) Read(name string) ([]byte, error) {
	e, ok := a.entries[name]
	if !ok {
		return nil, fmt.Errorf("%q: %w", name, os.ErrNotExist)
	}
	if e.size > MaxEntrySize {
		return nil, fmt.Errorf("%q: too large, %d bytes", name, e.size)
	}

	data := make([]byte, e.size)
	if _, err := a.file.ReadAt(data, e.offset); err != nil {
		return nil, fmt.Errorf("reading %q: %w", name, err)
	}

	return data, nil
}

// Close closes the package.
func (a *Archive) Close() error {
	return a.file.Close()
}
