package config_test

import (
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/infrastructure/config"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/viper"
)

var (
	writeSet = config.New("writetest")
	_        = writeSet.String("writetest.key", "", "a key")
	_        = writeSet.String("writetest.other", "kept", "another setting")
)

var _ = Describe("Writing a config file", func() {
	var path string

	BeforeEach(func() {
		config.NeverSave("writetest.key")
		path = filepath.Join(GinkgoT().TempDir(), "config.yaml")
		GinkgoT().Setenv("WRITETEST_KEY", "from-the-environment")
	})

	saved := func() string {
		GinkgoHelper()
		data, err := os.ReadFile(filepath.Clean(path))
		Expect(err).ToNot(HaveOccurred())

		return string(data)
	}

	It("leaves out a setting that is never saved", func() {
		Expect(viper.GetString("writetest.key")).To(Equal("from-the-environment"))

		Expect(config.SaveNew(path)).To(Succeed())

		Expect(saved()).To(ContainSubstring("other: kept"))
		Expect(saved()).ToNot(ContainSubstring("from-the-environment"))
	})

	It("keeps the value the file already holds", func() {
		Expect(os.WriteFile(path, []byte("writetest:\n  key: from-the-file\n"), 0o600)).To(Succeed())

		Expect(config.Save(path)).To(Succeed())

		Expect(saved()).To(ContainSubstring("key: from-the-file"))
		Expect(saved()).ToNot(ContainSubstring("from-the-environment"))
	})

	It("does not replace a file with SaveNew", func() {
		Expect(os.WriteFile(path, []byte("mine: true\n"), 0o600)).To(Succeed())

		var exists viper.ConfigFileAlreadyExistsError
		Expect(config.SaveNew(path)).To(BeAssignableToTypeOf(exists))
		Expect(saved()).To(Equal("mine: true\n"))
	})
})
