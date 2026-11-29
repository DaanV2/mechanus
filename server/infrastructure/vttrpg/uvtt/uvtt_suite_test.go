package uvtt_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestUVTT(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "UVTT Suite")
}
