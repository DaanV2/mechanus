package secrets

import (
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
	"github.com/DaanV2/mechanus/server/infrastructure/config/paths"
)

// KeyFileName is the name of the key file the server creates in its state folder.
const KeyFileName = "secrets.key"

var (
	// ConfigSet is the configuration set of the secret storage.
	ConfigSet      = config.New("secrets")
	EncryptionFlag = ConfigSet.Bool("secrets.encryption", true, "Encrypt the secrets stored in the database, such as the keys that sign logins")
	KeyFlag        = ConfigSet.String("secrets.key", "", "The key that encrypts the stored secrets: 32 random bytes in base64. Prefer the environment variable, a flag shows in the process list")
	KeyFileFlag    = ConfigSet.String("secrets.key-file", "", "A file holding the key that encrypts the stored secrets. Without a key or a key file, "+KeyFileName+" in the state folder is used, and created when missing")
)

func init() {
	config.NeverSave("secrets.key")
}

// Config says whether secrets are encrypted and where the key comes from.
type Config struct {
	Encryption     bool   // Whether new secrets are encrypted
	Key            string // The key itself, wins over the files
	KeyFile        string // A file holding the key, has to exist
	DefaultKeyFile string // Used without Key and KeyFile, created when a key is needed
}

// GetConfig retrieves the settings of the secret storage.
func GetConfig() Config {
	cfg := Config{
		Encryption: EncryptionFlag.Value(),
		Key:        KeyFlag.Value(),
		KeyFile:    KeyFileFlag.Value(),
	}

	// Without a state folder there is no default file, which only matters when a key is needed
	if dir, err := paths.GetStateDir(); err == nil {
		cfg.DefaultKeyFile = filepath.Join(dir, KeyFileName)
	}

	return cfg
}
