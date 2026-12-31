package infrastructure_test

import (
	"context"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/infrastructure/authentication"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/stores/keyvalue"
	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

var _ = Describe("Stored secrets", func() {
	var (
		db  *persistence.DB
		cfg secrets.Config
	)

	BeforeEach(func(ctx SpecContext) {
		db = util_test.CreateDatabase(ctx)
		cfg = secrets.Config{Encryption: true, DefaultKeyFile: filepath.Join(GinkgoT().TempDir(), secrets.KeyFileName)}
	})

	rows := func(ctx context.Context) []models.KeyValue {
		GinkgoHelper()
		var result []models.KeyValue
		Expect(db.WithContext(ctx).Find(&result).Error).To(Succeed())

		return result
	}

	// signingKey signs with a key stored by the given provider
	signingKey := func(ctx context.Context, provider keyvalue.StorageProvider[*authentication.KeyData]) string {
		GinkgoHelper()
		manager, err := authentication.NewKeyManager(provider)
		Expect(err).ToNot(HaveOccurred())
		Expect(manager.AfterInitialize(ctx)).To(Succeed())
		key, err := manager.GetSigningKey(ctx)
		Expect(err).ToNot(HaveOccurred())

		return key.GetID()
	}

	open := func(ctx context.Context) keyvalue.StorageProvider[*authentication.KeyData] {
		GinkgoHelper()
		box, err := components.OpenSecrets(ctx, db, cfg)
		Expect(err).ToNot(HaveOccurred())

		return keyvalue.SecretDBStorage[*authentication.KeyData](db, box)
	}

	// plainSigningKey stores a signing key as it was before secrets were encrypted
	plainSigningKey := func(ctx context.Context) string {
		GinkgoHelper()

		return signingKey(ctx, keyvalue.DBStorage[*authentication.KeyData](db))
	}

	It("encrypts plain signing keys, which stay the same", func(ctx SpecContext) {
		id := plainSigningKey(ctx)
		logCtx, logs := util_test.CaptureLogs(ctx)

		provider := open(logCtx)

		Expect(rows(ctx)).To(HaveLen(1))
		Expect(secrets.IsEncrypted(rows(ctx)[0].Value)).To(BeTrue())
		Expect(rows(ctx)[0].Value).ToNot(ContainSubstring("PRIVATE KEY"))
		Expect(signingKey(ctx, provider)).To(Equal(id))
		Expect(logs.String()).To(ContainSubstring(`"count":1`))
		Expect(logs.String()).ToNot(ContainSubstring("PRIVATE KEY"))
	})

	It("leaves them plain with encryption off", func(ctx SpecContext) {
		plainSigningKey(ctx)
		cfg.Encryption = false

		open(ctx)

		Expect(rows(ctx)[0].Value).To(ContainSubstring("PRIVATE KEY"))
		Expect(cfg.DefaultKeyFile).ToNot(BeAnExistingFile())
	})

	It("still reads encrypted secrets after encryption is turned off", func(ctx SpecContext) {
		id := signingKey(ctx, open(ctx))
		cfg.Encryption = false

		Expect(signingKey(ctx, open(ctx))).To(Equal(id))
	})

	DescribeTable("refuses to start without the right key, and changes nothing",
		func(ctx SpecContext, lose func(), expected error) {
			signingKey(ctx, open(ctx))
			Expect(db.WithContext(ctx).Create(&models.KeyValue{Key: "app/KeyData/plain", Value: []byte("plain")}).Error).To(Succeed())
			before := rows(ctx)
			lose()

			_, err := components.OpenSecrets(ctx, db, cfg)

			Expect(err).To(MatchError(expected))
			Expect(err.Error()).To(ContainSubstring("mechanus secrets reset"))
			Expect(rows(ctx)).To(Equal(before))
		},
		Entry("key file lost", func() {
			cfg.DefaultKeyFile = filepath.Join(GinkgoT().TempDir(), secrets.KeyFileName)
		}, secrets.ErrKeyMissing),
		Entry("another key", func() {
			cfg.Key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		}, secrets.ErrWrongKey),
	)

	It("starts with a new key after a reset, which keeps plain values", func(ctx SpecContext) {
		id := signingKey(ctx, open(ctx))
		Expect(db.WithContext(ctx).Create(&models.KeyValue{Key: "state/scene/cave", Value: []byte("state")}).Error).To(Succeed())
		cfg.DefaultKeyFile = filepath.Join(GinkgoT().TempDir(), secrets.KeyFileName)
		logCtx, logs := util_test.CaptureLogs(ctx)

		Expect(components.ResetSecrets(logCtx, db)).To(Equal(1))

		Expect(logs.String()).To(ContainSubstring(`"count":1`))
		Expect(rows(ctx)).To(HaveLen(1))
		Expect(signingKey(ctx, open(ctx))).ToNot(Equal(id))
	})

	It("is prepared in a span, which fails when the secrets can't be read", func(ctx SpecContext) {
		exporter := tracetest.NewInMemoryExporter()
		previous := otel.GetTracerProvider()
		otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter)))
		DeferCleanup(func() { otel.SetTracerProvider(previous) })
		signingKey(ctx, open(ctx))
		cfg.DefaultKeyFile = filepath.Join(GinkgoT().TempDir(), secrets.KeyFileName)

		_, err := components.OpenSecrets(ctx, db, cfg)
		Expect(err).To(HaveOccurred())

		var prepared []codes.Code
		for _, span := range exporter.GetSpans() {
			if span.Name == "secrets.prepare" {
				prepared = append(prepared, span.Status.Code)
			}
		}
		Expect(prepared).To(Equal([]codes.Code{codes.Unset, codes.Error}))
	})
})
