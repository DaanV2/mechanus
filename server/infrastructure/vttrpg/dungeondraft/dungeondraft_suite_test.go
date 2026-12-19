package dungeondraft_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDungeondraft(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Dungeondraft Suite")
}
