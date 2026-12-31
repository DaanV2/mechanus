package components

import (
	"context"
	"slices"

	"github.com/DaanV2/mechanus/server/application/services/integrations"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
)

// secretPrefixes are where secrets are stored, every [keyvalue.SecretDBStorage] has to be listed here.
func secretPrefixes() []string {
	return slices.Concat(
		keyvalue.SecretPrefixes[*authentication.KeyData](),
		keyvalue.SecretPrefixes[*integrations.HueSettings](),
		keyvalue.SecretPrefixes[*integrations.MQTTSettings](),
	)
}

// OpenSecrets prepares the stored secrets and returns the box to read and write them with.
func OpenSecrets(ctx context.Context, db *persistence.DB, cfg secrets.Config) (*secrets.Box, error) {
	return keyvalue.OpenSecrets(ctx, db, cfg, secretPrefixes())
}

// ResetSecrets deletes the encrypted secrets and returns how many there were.
func ResetSecrets(ctx context.Context, db *persistence.DB) (int, error) {
	return keyvalue.ResetSecrets(ctx, db, secretPrefixes())
}
