package secrets

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// Help tells how to get out of an error about the key.
const Help = "supply the key with SECRETS_KEY or SECRETS_KEY_FILE"

// ErrInvalidKey is returned for a key that cannot be used. The value is never part of the error.
var ErrInvalidKey = errors.New("invalid secrets key, expected 32 random bytes in base64")

// Open finds the key and returns the box to seal and open secrets with. hasEncrypted says whether encrypted
// secrets are stored already: then no key is created, as a new one could not read them.
func Open(ctx context.Context, cfg Config, hasEncrypted bool) (*Box, error) {
	logger := logging.From(ctx)
	if !cfg.Encryption {
		logger.Warn("encryption of stored secrets is turned off")
	}

	key, source, err := findKey(cfg)
	if err != nil {
		return nil, err
	}

	switch {
	case key != nil:
		logger.Info("secrets key loaded", "source", source)
	case hasEncrypted:
		return nil, fmt.Errorf("%w: %s", ErrKeyMissing, Help)
	case cfg.Encryption:
		if key, err = createKey(cfg.DefaultKeyFile); err != nil {
			return nil, fmt.Errorf("creating the secrets key, %s: %w", Help, err)
		}
		logger.Info("secrets key file created", "path", cfg.DefaultKeyFile)
	}

	return NewBox(key, cfg.Encryption)
}

// findKey returns the supplied key and where it came from, or no key when none is supplied.
func findKey(cfg Config) (key []byte, source string, err error) {
	if cfg.Key != "" {
		key, err = parseKey(cfg.Key)
		if err != nil {
			return nil, "", fmt.Errorf("SECRETS_KEY: %w", err)
		}

		return key, "secrets.key", nil
	}

	path := cfg.KeyFile
	if path == "" {
		path = cfg.DefaultKeyFile
	}
	if path == "" {
		return nil, "", nil
	}

	key, err = readKey(path)
	// Only the default file may be missing
	if cfg.KeyFile == "" && errors.Is(err, fs.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		err = fmt.Errorf("secrets key file %s: %w", path, err)
		// The default file is one nobody chose, so say how to choose another
		if cfg.KeyFile == "" {
			err = fmt.Errorf("%w, %s", err, Help)
		}

		return nil, "", err
	}

	return key, path, nil
}

func readKey(path string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}

	return parseKey(string(data))
}

func parseKey(value string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(key) != KeySize {
		return nil, ErrInvalidKey
	}

	return key, nil
}

// createKey writes a new key to the file, which must not exist yet.
func createKey(path string) ([]byte, error) {
	if path == "" {
		return nil, errors.New("there is no state folder to create the key file in")
	}

	key := make([]byte, KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("generating a key: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("creating the folder of the key file: %w", err)
	}

	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("creating the key file: %w", err)
	}

	_, werr := file.WriteString(base64.StdEncoding.EncodeToString(key) + "\n")
	if err := errors.Join(werr, file.Sync(), file.Close()); err != nil {
		// Half a key would stop every next start
		return nil, errors.Join(fmt.Errorf("writing the key file: %w", err), os.Remove(path))
	}

	return key, nil
}
