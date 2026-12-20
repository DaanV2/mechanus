package xos_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestOs(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Extension Os Suite")
}
