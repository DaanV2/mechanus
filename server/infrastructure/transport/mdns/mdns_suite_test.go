package mdns_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMDNS(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "mDNS Suite")
}
