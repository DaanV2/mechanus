// Package auditlog stores the audit logs of the campaigns as files: `<dir>/<campaign id>/logs/<start time>.log`.
package auditlog

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// MaxFileSize is the size after which a new file is started.
	MaxFileSize = 10 << 20

	extension = ".log"
	// nameLayout sorts by time and has no characters a file system refuses.
	nameLayout = "20060102T150405.000000000Z"
)

// ErrInvalidCampaignID is returned for a campaign ID that can't be used as a folder name.
var ErrInvalidCampaignID = errors.New("invalid campaign id")

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Writer appends to the newest file of a campaign, and starts another one when that is full. Nothing is ever removed.
type Writer struct {
	dir     string
	maxSize int64

	lock sync.Mutex
	// current is the file of every campaign that was written to, by campaign ID
	current map[string]string
}

// NewWriter creates a Writer that keeps the logs in dir, in files of at most maxSize, unless one line is bigger.
func NewWriter(dir string, maxSize int64) *Writer {
	return &Writer{dir: dir, maxSize: maxSize, current: map[string]string{}}
}

// Append adds the line to the log of the campaign, at is the time of the line.
func (w *Writer) Append(campaignID string, at time.Time, line []byte) error {
	if !validID.MatchString(campaignID) {
		return fmt.Errorf("%q: %w", campaignID, ErrInvalidCampaignID)
	}
	w.lock.Lock()
	defer w.lock.Unlock()

	folder := filepath.Join(w.dir, campaignID, "logs")
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return fmt.Errorf("creating the log folder: %w", err)
	}
	line = append(slices.Clip(line), '\n')

	path, known := w.current[campaignID]
	if !known {
		var err error
		if path, err = newest(folder); err != nil {
			return err
		}
		// A server that stopped halfway a line must not get the next one stuck to it
		if path != "" && !endsLine(path) {
			line = append([]byte{'\n'}, line...)
		}
	}
	if info, err := os.Stat(path); err != nil || (info.Size() > 0 && info.Size()+int64(len(line)) > w.maxSize) {
		path = filepath.Join(folder, at.UTC().Format(nameLayout)+extension)
	}

	if err := appendTo(path, line); err != nil {
		delete(w.current, campaignID) // Look again next time, the file may have half a line now

		return err
	}
	w.current[campaignID] = path

	return nil
}

func appendTo(path string, data []byte) (err error) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("opening the log: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("writing the log: %w", err)
	}

	return nil
}

// newest returns the last log file of the folder, empty without one.
func newest(folder string) (string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("reading the log folder: %w", err)
	}
	// Sorted by name, which is by start time
	for _, entry := range slices.Backward(entries) {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), extension) {
			return filepath.Join(folder, entry.Name()), nil
		}
	}

	return "", nil
}

// endsLine is whether the file is empty or ends with a newline, also true when it can't be read.
func endsLine(path string) bool {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return true
	}
	defer func() { _ = file.Close() }()

	if _, err := file.Seek(-1, io.SeekEnd); err != nil {
		return true
	}
	last := make([]byte, 1)
	if _, err := file.Read(last); err != nil {
		return true
	}

	return last[0] == '\n'
}
