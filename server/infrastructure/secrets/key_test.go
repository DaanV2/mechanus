package secrets_test

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/DaanV2/mechanus/server/infrastructure/secrets"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Open", func() {
	var (
		dir string
		cfg secrets.Config
	)

	key := func(b string) string {
		return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(b, secrets.KeySize)))
	}

	write := func(name, content string) string {
		GinkgoHelper()
		path := filepath.Join(dir, name)
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())

		return path
	}

	// opensWith reports that the box made from cfg reads what a box of the key sealed
	opensWith := func(ctx context.Context, want string) {
		GinkgoHelper()
		box, err := secrets.Open(ctx, cfg, true)
		Expect(err).ToNot(HaveOccurred())

		raw, err := base64.StdEncoding.DecodeString(want)
		Expect(err).ToNot(HaveOccurred())
		other, err := secrets.NewBox(raw, true)
		Expect(err).ToNot(HaveOccurred())
		sealed, err := other.Seal("name", []byte("value"))
		Expect(err).ToNot(HaveOccurred())

		Expect(box.Open("name", sealed)).To(Equal([]byte("value")))
	}

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		cfg = secrets.Config{Encryption: true, DefaultKeyFile: filepath.Join(dir, "state", secrets.KeyFileName)}
	})

	It("creates the key file once, in a folder it creates", func(ctx SpecContext) {
		_, err := secrets.Open(ctx, cfg, false)
		Expect(err).ToNot(HaveOccurred())

		created, err := os.ReadFile(cfg.DefaultKeyFile)
		Expect(err).ToNot(HaveOccurred())
		opensWith(ctx, strings.TrimSpace(string(created)))
		Expect(os.ReadFile(cfg.DefaultKeyFile)).To(Equal(created))

		if runtime.GOOS != "windows" {
			info, err := os.Stat(cfg.DefaultKeyFile)
			Expect(err).ToNot(HaveOccurred())
			Expect(info.Mode().Perm()).To(Equal(os.FileMode(0o600)))
		}
	})

	It("takes the key over the key file, and the key file over the default", func(ctx SpecContext) {
		cfg.DefaultKeyFile = write("default.key", key("a"))
		cfg.KeyFile = write("given.key", key("b")+"\n")
		opensWith(ctx, key("b"))

		cfg.Key = key("c")
		opensWith(ctx, key("c"))
	})

	It("does not start without the configured key file, and creates nothing", func(ctx SpecContext) {
		cfg.KeyFile = filepath.Join(dir, "missing.key")

		_, err := secrets.Open(ctx, cfg, false)

		Expect(err).To(MatchError(os.ErrNotExist))
		Expect(cfg.KeyFile).ToNot(BeAnExistingFile())
		Expect(cfg.DefaultKeyFile).ToNot(BeAnExistingFile())
	})

	It("creates no key while encrypted secrets exist", func(ctx SpecContext) {
		_, err := secrets.Open(ctx, cfg, true)

		Expect(err).To(MatchError(secrets.ErrKeyMissing))
		Expect(err.Error()).To(ContainSubstring("SECRETS_KEY_FILE"))
		Expect(cfg.DefaultKeyFile).ToNot(BeAnExistingFile())
	})

	It("creates no key with encryption off, and warns", func(ctx SpecContext) {
		logCtx, logs := util_test.CaptureLogs(ctx)
		cfg.Encryption = false

		_, err := secrets.Open(logCtx, cfg, false)

		Expect(err).ToNot(HaveOccurred())
		Expect(cfg.DefaultKeyFile).ToNot(BeAnExistingFile())
		Expect(logs.String()).To(ContainSubstring("turned off"))
	})

	It("says how to supply a key when the file can't be written", func(ctx SpecContext) {
		cfg.DefaultKeyFile = filepath.Join(write("a-file", ""), secrets.KeyFileName)

		_, err := secrets.Open(ctx, cfg, false)

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(And(ContainSubstring("SECRETS_KEY"), ContainSubstring("SECRETS_KEY_FILE")))
	})

	It("says how to supply a key when the default file can't be read", func(ctx SpecContext) {
		Expect(os.MkdirAll(cfg.DefaultKeyFile, 0o700)).To(Succeed())

		_, err := secrets.Open(ctx, cfg, false)

		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(And(ContainSubstring("SECRETS_KEY"), ContainSubstring("SECRETS_KEY_FILE")))
	})

	DescribeTable("refuses an unusable key without showing it",
		func(ctx SpecContext, value string) {
			logCtx, logs := util_test.CaptureLogs(ctx)
			cfg.Key = value

			_, err := secrets.Open(logCtx, cfg, false)

			Expect(err).To(MatchError(secrets.ErrInvalidKey))
			Expect(err.Error()).ToNot(ContainSubstring(value))
			Expect(logs.String()).ToNot(ContainSubstring(value))
		},
		Entry("not base64", "correct horse battery staple"),
		Entry("too short", base64.StdEncoding.EncodeToString([]byte("short"))),
	)

	It("logs where the key came from, not the key", func(ctx SpecContext) {
		logCtx, logs := util_test.CaptureLogs(ctx)

		_, err := secrets.Open(logCtx, cfg, false)
		Expect(err).ToNot(HaveOccurred())
		cfg.Key = key("z")
		_, err = secrets.Open(logCtx, cfg, false)
		Expect(err).ToNot(HaveOccurred())

		created, err := os.ReadFile(cfg.DefaultKeyFile)
		Expect(err).ToNot(HaveOccurred())
		Expect(logs.String()).To(And(ContainSubstring("secrets key file created"), ContainSubstring(`"source":"secrets.key"`)))
		Expect(logs.String()).ToNot(Or(ContainSubstring(cfg.Key), ContainSubstring(strings.TrimSpace(string(created)))))
	})
})
