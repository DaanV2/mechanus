package keyvalue

import (
	"context"
	"fmt"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	"github.com/DaanV2/mechanus/server/infrastructure/telemetry"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xtrace"
	"github.com/daanv2/go-kit/generics"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SecretDBStorage is [DBStorage] for secrets: what it stores is sealed by the box.
func SecretDBStorage[T Identifiable](db *persistence.DB, box *secrets.Box) StorageProvider[T] {
	return &dbProvider[T]{db: db, name: generics.NameOf[T](), box: box}
}

// SecretPrefixes are the key prefixes under which [SecretDBStorage] stores the secrets of a type.
func SecretPrefixes[T Identifiable]() []string {
	name := generics.NameOf[T]()

	return []string{"app/" + name + "/", "user/" + name + "/", "state/" + name + "/"}
}

// OpenSecrets finds the key of the secrets under the prefixes and returns the box for them. It first checks
// that every encrypted secret can be read, so a wrong key changes nothing, and then encrypts the plain ones.
func OpenSecrets(ctx context.Context, db *persistence.DB, cfg secrets.Config, prefixes []string) (*secrets.Box, error) {
	ctx, span, logger := telemetry.SpanLogger(ctx, "secrets.prepare")
	defer span.End()

	rows, err := secretRows(ctx, db, prefixes)
	if err != nil {
		xtrace.Fail(span, err)

		return nil, err
	}

	var encrypted, plain []models.KeyValue
	for _, row := range rows {
		if secrets.IsEncrypted(row.Value) {
			encrypted = append(encrypted, row)
		} else {
			plain = append(plain, row)
		}
	}

	box, err := secrets.Open(ctx, cfg, len(encrypted) > 0)
	if err != nil {
		err = withResetHelp(err, len(encrypted))
		xtrace.Fail(span, err)

		return nil, err
	}

	for _, row := range encrypted {
		if _, err := box.Open(row.Key, row.Value); err != nil {
			err = withResetHelp(fmt.Errorf("reading the secret %s: %w", row.Key, err), len(encrypted))
			xtrace.Fail(span, err)

			return nil, err
		}
	}

	if !box.Encrypts() || len(plain) == 0 {
		return box, nil
	}

	for _, row := range plain {
		if err := encryptRow(ctx, db, box, row); err != nil {
			err = fmt.Errorf("encrypting the secret %s: %w", row.Key, err)
			xtrace.Fail(span, err)

			return nil, err
		}
	}
	logger.Info("stored secrets encrypted", "count", len(plain))

	return box, nil
}

// ResetSecrets deletes the encrypted secrets under the prefixes and returns how many there were.
func ResetSecrets(ctx context.Context, db *persistence.DB, prefixes []string) (int, error) {
	rows, err := secretRows(ctx, db, prefixes)
	if err != nil {
		return 0, err
	}

	count := 0
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, row := range rows {
			if !secrets.IsEncrypted(row.Value) {
				continue
			}
			if err := tx.Delete(&models.KeyValue{Key: row.Key}).Error; err != nil {
				return fmt.Errorf("deleting the secret %s: %w", row.Key, err)
			}
			count++
		}

		return nil
	})
	if err != nil {
		return 0, err
	}
	logging.From(ctx).Info("encrypted secrets deleted", "count", count)

	return count, nil
}

// withResetHelp adds the way out when there are secrets that could be given up.
func withResetHelp(err error, encrypted int) error {
	if encrypted == 0 {
		return err
	}

	return fmt.Errorf("%w (if the key is lost, `mechanus secrets reset` deletes the encrypted secrets)", err)
}

func secretRows(ctx context.Context, db *persistence.DB, prefixes []string) ([]models.KeyValue, error) {
	var result []models.KeyValue
	for _, prefix := range prefixes {
		var rows []models.KeyValue
		// clause.Like quotes the column for the dialect: `key` is MySQL only and a syntax error on Postgres
		if err := db.WithContext(ctx).Where(clause.Like{Column: clause.Column{Name: "key"}, Value: prefix + "%"}).Find(&rows).Error; err != nil {
			return nil, fmt.Errorf("listing the secrets under %s: %w", prefix, err)
		}
		result = append(result, rows...)
	}

	return result, nil
}

func encryptRow(ctx context.Context, db *persistence.DB, box *secrets.Box, row models.KeyValue) error {
	value, err := box.Seal(row.Key, row.Value)
	if err != nil {
		return err
	}

	return db.WithContext(ctx).Save(&models.KeyValue{Key: row.Key, Value: value}).Error
}
