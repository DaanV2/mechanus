package xos_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xos"
	"github.com/charmbracelet/log"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type failingCloser struct{}

func (failingCloser) Close() error { return errors.New("disk on fire") }

var _ = Describe("CloseOrReport", func() {
	var (
		output *bytes.Buffer
		logger *log.Logger
	)

	BeforeEach(func() {
		output = &bytes.Buffer{}
		logger = log.New(output)
	})

	It("ignores nil", func() {
		xos.CloseOrReport(nil, logger)

		Expect(output.String()).To(BeEmpty())
	})

	It("ignores a nil pointer", func() {
		var f *os.File
		xos.CloseOrReport(f, logger)

		Expect(output.String()).To(BeEmpty())
	})

	It("logs a failure to close", func() {
		xos.CloseOrReport(failingCloser{}, logger)

		Expect(output.String()).To(ContainSubstring("disk on fire"))
	})

	It("names the file it could not close", func() {
		f, err := os.Create(filepath.Join(GinkgoT().TempDir(), "closed.txt"))
		Expect(err).ToNot(HaveOccurred())
		Expect(f.Close()).To(Succeed())

		xos.CloseOrReport(f, logger)

		Expect(output.String()).To(ContainSubstring("closed.txt"))
	})
})
