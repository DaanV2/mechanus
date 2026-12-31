package cmd_secrets_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"

	cmd_secrets "github.com/DaanV2/mechanus/server/cmd/secrets"
	"github.com/DaanV2/mechanus/server/components"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var _ = Describe("secrets reset", func() {
	var dsn string

	// database opens the database of the command, for one use
	database := func(ctx context.Context, use func(db *persistence.DB)) {
		GinkgoHelper()
		db, err := components.SetupDatabase(ctx, persistence.WithType(persistence.SQLite), persistence.WithDSN(dsn))
		Expect(err).ToNot(HaveOccurred())
		use(db)
		Expect(db.Close(ctx)).To(Succeed())
	}

	count := func(ctx context.Context) (result int64) {
		database(ctx, func(db *persistence.DB) {
			Expect(db.WithContext(ctx).Model(&models.KeyValue{}).Count(&result).Error).To(Succeed())
		})

		return result
	}

	BeforeEach(func(ctx SpecContext) {
		dsn = filepath.Join(GinkgoT().TempDir(), "db.sqlite")
		viper.Set("database.dsn", dsn)
		DeferCleanup(func() { viper.Set("database.dsn", nil) })

		database(ctx, func(db *persistence.DB) {
			row := &models.KeyValue{Key: "app/KeyData/one", Value: []byte("\x00mse\x01rest")}
			Expect(db.WithContext(ctx).Create(row).Error).To(Succeed())
		})
	})

	run := func(ctx context.Context, input string, args ...string) string {
		GinkgoHelper()
		root := &cobra.Command{Use: "mechanus"}
		cmd_secrets.AddCommand(root)
		out := &bytes.Buffer{}
		root.SetOut(out)
		root.SetErr(out)
		root.SetIn(strings.NewReader(input))
		root.SetArgs(append([]string{"secrets", "reset"}, args...))
		Expect(root.ExecuteContext(ctx)).To(Succeed())

		return out.String()
	}

	DescribeTable("deletes nothing without confirmation",
		func(ctx SpecContext, input string) {
			Expect(run(ctx, input)).To(ContainSubstring("Nothing deleted"))
			Expect(count(ctx)).To(BeEquivalentTo(1))
		},
		Entry("no", "no\n"),
		Entry("no input", ""),
	)

	DescribeTable("deletes the encrypted secrets when confirmed",
		func(ctx SpecContext, input string, args ...string) {
			Expect(run(ctx, input, args...)).To(ContainSubstring("1 secrets deleted"))
			Expect(count(ctx)).To(BeZero())
		},
		Entry("typed", "yes\n"),
		Entry("flag", "", "--yes"),
	)
})
