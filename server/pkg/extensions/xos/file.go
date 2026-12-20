package xos

import (
	"io"
	"os"
	"reflect"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xio"
	"github.com/charmbracelet/log"
)

const (
	// DEFAULT_FILE_PERMISSIONS is the default file permission mode used when creating files.
	DEFAULT_FILE_PERMISSIONS = xio.DEFAULT_FILE_PERMISSIONS
)

// WriteFile writes data to the named file with default file permissions.
func WriteFile(name string, data []byte) error {
	return os.WriteFile(name, data, xio.DEFAULT_FILE_PERMISSIONS)
}

// CloseOrReport closes c, such as a file or a response body. If that fails, the error is logged to the given logger.
// If the given logger is nil, the default [log.Default] is used. A nil c, or a nil pointer in it, is ignored.
func CloseOrReport(c io.Closer, logger *log.Logger) {
	if isNil(c) {
		return
	}

	err := c.Close()
	if err == nil {
		return
	}

	if logger == nil {
		logger = logging.Default()
	}

	if named, ok := c.(interface{ Name() string }); ok {
		logger = logger.With("file", named.Name())
	}
	logger.Error("error closing", "error", err)
}

// isNil reports whether c is nil, or an interface holding a nil pointer, such as the file of a failed [os.Open].
func isNil(c io.Closer) bool {
	if c == nil {
		return true
	}
	v := reflect.ValueOf(c)

	return v.Kind() == reflect.Pointer && v.IsNil()
}
