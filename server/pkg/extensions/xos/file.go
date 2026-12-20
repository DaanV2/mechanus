package xos

import (
	"io"
	"os"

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
// If the given logger is nil, the default [log.Default] is used
func CloseOrReport(c io.Closer, logger *log.Logger) {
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
