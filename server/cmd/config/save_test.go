package cmd_config_test

import (
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/cmd"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("config save", func() {
	It("leaves the secrets key out", func() {
		const key = "c2VjcmV0c2VjcmV0c2VjcmV0c2VjcmV0c2VjcmV0MTI="
		GinkgoT().Setenv("SECRETS_KEY", key)
		path := filepath.Join(GinkgoT().TempDir(), "config.yaml")
		root := cmd.RootCommand()
		root.SetArgs([]string{"config", "save", "--path", path})

		Expect(root.Execute()).To(Succeed())

		data, err := os.ReadFile(filepath.Clean(path))
		Expect(err).ToNot(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("encryption:"))
		Expect(string(data)).ToNot(ContainSubstring(key))
	})
})
