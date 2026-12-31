package infrastructure_test

import (
	"bytes"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	"github.com/DaanV2/mechanus/server/pkg/extensions/xcrypto"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Secret storage", func() {
	It("stores a signing key unreadable, and loads it again", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		box, err := secrets.NewBox(bytes.Repeat([]byte{1}, secrets.KeySize), true)
		Expect(err).ToNot(HaveOccurred())
		storage, err := keyvalue.SecretDBStorage[*authentication.KeyData](db, box).AppStorage()
		Expect(err).ToNot(HaveOccurred())
		generated, err := xcrypto.GenerateRSAKeys()
		Expect(err).ToNot(HaveOccurred())

		Expect(storage.Set(ctx, authentication.NewKeyData(generated.ID(), generated.Private(), time.Now()))).To(Succeed())

		var row models.KeyValue
		Expect(db.WithContext(ctx).Take(&row).Error).To(Succeed())
		Expect(row.Key).To(HavePrefix(keyvalue.SecretPrefixes[*authentication.KeyData]()[0]))
		Expect(secrets.IsEncrypted(row.Value)).To(BeTrue())
		Expect(row.Value).ToNot(ContainSubstring("PRIVATE KEY"))

		loaded, err := storage.Get(ctx, generated.ID())
		Expect(err).ToNot(HaveOccurred())
		Expect(loaded.Private()).To(Equal(generated.Private()))
	})
})
